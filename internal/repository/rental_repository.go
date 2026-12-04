package repository

import (
	"context"
	"errors"
	"game-console-rental/internal/domain"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RentalRepository struct {
	db *gorm.DB
}

func NewRentalRepository(db *gorm.DB) *RentalRepository {
	return &RentalRepository{
		db: db,
	}
}

var _ domain.RentalRepository = (*RentalRepository)(nil)

func (r *RentalRepository) Create(
	ctx context.Context,
	userID int64,
	consoleID int64,
	rentalPlanID int64,
) (*domain.CreateRentalResult, error) {

	var result domain.CreateRentalResult

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Lock customer
			var user domain.User

			err := tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&user, userID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			}

			if err != nil {
				return err
			}

			// 2. Check overdue rentals
			var overdueCount int64

			err = tx.Model(&domain.Rental{}).
				Where(
					"user_id = ? AND status = ? AND due_date < ?",
					userID,
					domain.RentalStatusRented,
					time.Now().UTC(),
				).
				Count(&overdueCount).Error

			if err != nil {
				return err
			}

			if overdueCount > 0 {
				return domain.ErrOverdueRentalExists
			}

			// 3. Lock console
			var console domain.Console

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).
				Preload("Platform").
				First(&console, consoleID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrConsoleNotFound
			}

			if err != nil {
				return err
			}

			if !console.Availability {
				return domain.ErrConsoleNotAvailable
			}

			// 4. Lock rental plan
			var plan domain.RentalPlan

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&plan, rentalPlanID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrRentalPlanNotFound
			}

			if err != nil {
				return err
			}

			// 5. Validate rental plan
			if !plan.IsActive {
				return domain.ErrRentalPlanInactive
			}

			if console.PlatformID != plan.PlatformID {
				return domain.ErrRentalPlanMismatch
			}

			// 6. Calculate total payment safely
			if plan.Price <= 0 ||
				console.SecurityDeposit <= 0 ||
				plan.Price > math.MaxInt64-console.SecurityDeposit {

				return errors.New("invalid rental pricing")
			}

			totalPayment := plan.Price +
				console.SecurityDeposit

			if user.DepositAmount < totalPayment {

				return &domain.InsufficientBalanceError{
					AvailableBalance: user.DepositAmount,
					RequiredBalance:  totalPayment,
				}
			}

			// 7. Determine rental dates
			now := time.Now().UTC()

			// Recheck overdue after acquiring all locks.
			err = tx.Model(&domain.Rental{}).
				Where(
					"user_id = ? AND status = ? AND due_date < ?",
					userID,
					domain.RentalStatusRented,
					now,
				).
				Count(&overdueCount).Error

			if err != nil {
				return err
			}

			if overdueCount > 0 {
				return domain.ErrOverdueRentalExists
			}

			dueDate := now.AddDate(
				0,
				0,
				plan.DurationDays,
			)

			// 8. Deduct customer balance
			balanceUpdate := tx.Model(&domain.User{}).
				Where(
					"id = ? AND deposit_amount >= ?",
					userID,
					totalPayment,
				).
				Update(
					"deposit_amount",
					gorm.Expr(
						"deposit_amount - ?",
						totalPayment,
					),
				)

			if balanceUpdate.Error != nil {
				return balanceUpdate.Error
			}

			if balanceUpdate.RowsAffected != 1 {
				return domain.ErrInsufficientBalance
			}

			// 9. Update console availability
			consoleUpdate := tx.Model(&domain.Console{}).
				Where(
					"id = ? AND availability = ?",
					consoleID,
					true,
				).
				Update("availability", false)

			if consoleUpdate.Error != nil {
				return consoleUpdate.Error
			}

			if consoleUpdate.RowsAffected != 1 {
				return domain.ErrConsoleNotAvailable
			}

			// 10. Create rental snapshot
			rental := domain.Rental{
				UserID:          userID,
				ConsoleID:       consoleID,
				RentalPlanID:    rentalPlanID,
				DurationDays:    plan.DurationDays,
				RentalCost:      plan.Price,
				SecurityDeposit: console.SecurityDeposit,
				Status:          domain.RentalStatusRented,
				RentedAt:        now,
				DueDate:         dueDate,
			}

			err = tx.Create(&rental).Error

			if err != nil {
				var pgErr *pgconn.PgError

				if errors.As(err, &pgErr) &&
					pgErr.Code == "23505" &&
					pgErr.ConstraintName == "idx_active_console" {

					return domain.ErrConsoleNotAvailable
				}

				return err
			}

			// 11. Populate response associations
			console.Availability = false

			rental.Console = console
			rental.RentalPlan = plan

			result = domain.CreateRentalResult{
				Rental: rental,
				RemainingBalance: user.DepositAmount -
					totalPayment,
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *RentalRepository) FindAllByUserID(
	ctx context.Context,
	filter domain.CustomerRentalFilter,
) ([]domain.Rental, int64, error) {

	rentals := make([]domain.Rental, 0)
	var totalItems int64

	// 1. Build ownership-based query
	query := r.db.WithContext(ctx).
		Model(&domain.Rental{}).
		Joins(`
			JOIN consoles
			ON consoles.id = rentals.console_id
		`).
		Where("rentals.user_id = ?", filter.UserID)

	// 2. Filter platform
	if filter.PlatformID > 0 {
		query = query.Where(
			"consoles.platform_id = ?",
			filter.PlatformID,
		)
	}

	// 3. Filter rental status
	query = applyRentalStatusFilter(
		query,
		filter.Status,
		filter.Now,
	)

	// 4. Count matching records
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// 5. Load associations
	query = preloadRentalAssociations(query)

	// 6. Retrieve paginated records
	err := query.
		Select("rentals.*").
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Table: "rentals",
				Name:  "created_at",
			},
			Desc: filter.Order == "desc",
		}).
		Order("rentals.id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&rentals).Error

	if err != nil {
		return nil, 0, err
	}

	return rentals, totalItems, nil
}

func (r *RentalRepository) FindByIDAndUserID(
	ctx context.Context,
	rentalID int64,
	userID int64,
) (*domain.Rental, error) {

	var rental domain.Rental

	query := preloadRentalAssociations(
		r.db.WithContext(ctx),
	)

	err := query.
		Where(
			"rentals.id = ? AND rentals.user_id = ?",
			rentalID,
			userID,
		).
		First(&rental).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrRentalNotFound
	}

	if err != nil {
		return nil, err
	}

	return &rental, nil
}

func applyAdminRentalFilters(
	query *gorm.DB,
	filter domain.AdminRentalFilter,
) *gorm.DB {

	// 1. Apply platform filter
	if filter.PlatformID > 0 {
		query = query.Where(
			"consoles.platform_id = ?",
			filter.PlatformID,
		)
	}

	// 2. Apply search filter
	if filter.Search != "" {

		search := "%" + filter.Search + "%"

		query = query.Where(
			`(
				users.name ILIKE ?
				OR users.email ILIKE ?
				OR platforms.name ILIKE ?
				OR consoles.serial_number ILIKE ?
			)`,
			search,
			search,
			search,
			search,
		)
	}

	// 3. Apply computed status filter
	return applyRentalStatusFilter(
		query,
		filter.Status,
		filter.Now,
	)
}

func (r *RentalRepository) FindAll(
	ctx context.Context,
	filter domain.AdminRentalFilter,
) ([]domain.Rental, int64, error) {

	rentals := make([]domain.Rental, 0)
	var totalItems int64

	// 1. Build base query
	query := r.db.WithContext(ctx).
		Model(&domain.Rental{}).
		Joins(`
			JOIN users
			ON users.id = rentals.user_id
		`).
		Joins(`
			JOIN consoles
			ON consoles.id = rentals.console_id
		`).
		Joins(`
			JOIN platforms
			ON platforms.id = consoles.platform_id
		`)

	// 2. Apply filters
	query = applyAdminRentalFilters(
		query,
		filter,
	)

	// 3. Count matching records
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// 4. Load associations
	query = preloadAdminRentalAssociations(query)

	// 5. Retrieve paginated records
	err := query.
		Select("rentals.*").
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Table: "rentals",
				Name:  "created_at",
			},
			Desc: filter.Order == "desc",
		}).
		Order("rentals.id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&rentals).Error

	if err != nil {
		return nil, 0, err
	}

	return rentals, totalItems, nil
}

func (r *RentalRepository) FindByID(
	ctx context.Context,
	rentalID int64,
) (*domain.Rental, error) {

	var rental domain.Rental

	query := preloadAdminRentalAssociations(
		r.db.WithContext(ctx),
	)

	err := query.
		First(&rental, rentalID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrRentalNotFound
	}

	if err != nil {
		return nil, err
	}

	return &rental, nil
}

func applyRentalStatusFilter(
	query *gorm.DB,
	status string,
	now time.Time,
) *gorm.DB {

	switch status {

	case domain.RentalStatusRented:

		query = query.Where(
			"rentals.status = ? AND rentals.due_date >= ?",
			domain.RentalStatusRented,
			now,
		)

	case domain.RentalStatusOverdue:

		query = query.Where(
			"rentals.status = ? AND rentals.due_date < ?",
			domain.RentalStatusRented,
			now,
		)

	case domain.RentalStatusReturned:

		query = query.Where(
			"rentals.status = ?",
			domain.RentalStatusReturned,
		)
	}

	return query
}

func preloadRentalAssociations(
	query *gorm.DB,
) *gorm.DB {

	return query.
		Preload("Console").
		Preload("Console.Platform").
		Preload("RentalPlan")
}

func preloadAdminRentalAssociations(
	query *gorm.DB,
) *gorm.DB {

	return preloadRentalAssociations(query).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email")
		})
}

func (r *RentalRepository) Return(
	ctx context.Context,
	rentalID int64,
	adminID int64,
) (*domain.ReturnRentalResult, error) {

	var result domain.ReturnRentalResult

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Find rental reference
			var reference domain.Rental

			err := tx.Select(
				"id",
				"user_id",
				"console_id",
			).First(&reference, rentalID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrRentalNotFound
			}

			if err != nil {
				return err
			}

			// 2. Lock customer
			var user domain.User

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&user, reference.UserID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			}

			if err != nil {
				return err
			}

			// 3. Lock console
			var console domain.Console

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&console, reference.ConsoleID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrConsoleNotFound
			}

			if err != nil {
				return err
			}

			// 4. Lock and reload rental
			var rental domain.Rental

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&rental, rentalID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrRentalNotFound
			}

			if err != nil {
				return err
			}

			// 5. Validate rental status
			if rental.Status == domain.RentalStatusReturned {
				return domain.ErrRentalAlreadyReturned
			}

			if rental.Status != domain.RentalStatusRented {
				return errors.New("invalid stored rental status")
			}

			// 6. Validate data consistency
			if rental.UserID != user.ID ||
				rental.ConsoleID != console.ID ||
				console.Availability {

				return errors.New("inconsistent rental data")
			}

			// 7. Determine refund from snapshot
			refundAmount := rental.SecurityDeposit

			if refundAmount <= 0 ||
				user.DepositAmount > math.MaxInt64-refundAmount {

				return errors.New("invalid refund amount")
			}

			now := time.Now().UTC()

			// 8. Update rental status
			rentalUpdate := tx.Model(&domain.Rental{}).
				Where(
					"id = ? AND status = ?",
					rental.ID,
					domain.RentalStatusRented,
				).
				Updates(map[string]any{
					"status":      domain.RentalStatusReturned,
					"returned_by": adminID,
					"returned_at": now,
				})

			if rentalUpdate.Error != nil {
				return rentalUpdate.Error
			}

			if rentalUpdate.RowsAffected != 1 {
				return domain.ErrRentalAlreadyReturned
			}

			// 9. Refund security deposit atomically
			balanceUpdate := tx.Model(&domain.User{}).
				Where("id = ?", rental.UserID).
				Update(
					"deposit_amount",
					gorm.Expr(
						"deposit_amount + ?",
						refundAmount,
					),
				)

			if balanceUpdate.Error != nil {
				return balanceUpdate.Error
			}

			if balanceUpdate.RowsAffected != 1 {
				return domain.ErrUserNotFound
			}

			// 10. Restore console availability
			consoleUpdate := tx.Model(&domain.Console{}).
				Where(
					"id = ? AND availability = ?",
					rental.ConsoleID,
					false,
				).
				Update("availability", true)

			if consoleUpdate.Error != nil {
				return consoleUpdate.Error
			}

			if consoleUpdate.RowsAffected != 1 {
				return errors.New("console availability update failed")
			}

			// 11. Retrieve updated rental
			if err := tx.First(
				&rental,
				rental.ID,
			).Error; err != nil {
				return err
			}

			// 12. Populate transaction result
			result = domain.ReturnRentalResult{
				Rental:         rental,
				RefundedAmount: refundAmount,
				Availability:   true,
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
