package repository

import (
	"context"
	"errors"
	"time"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TopupRepository struct {
	db *gorm.DB
}

func NewTopupRepository(
	db *gorm.DB,
) *TopupRepository {

	return &TopupRepository{
		db: db,
	}
}

var _ domain.TopupRepository = (*TopupRepository)(nil)

func (r *TopupRepository) Create(
	ctx context.Context,
	topup *domain.Topup,
) error {

	return r.db.WithContext(ctx).
		Create(topup).Error
}

func (r *TopupRepository) FindAllByUserID(
	ctx context.Context,
	filter domain.CustomerTopupFilter,
) ([]domain.Topup, int64, error) {

	topups := make([]domain.Topup, 0)
	var totalItems int64

	// 1. Build ownership-based query
	query := r.db.WithContext(ctx).
		Model(&domain.Topup{}).
		Where("user_id = ?", filter.UserID)

	// 2. Apply status filter
	if filter.Status != "" {
		query = query.Where(
			"status = ?",
			filter.Status,
		)
	}

	// 3. Count matching records
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// 4. Retrieve paginated data
	err := query.
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Name: "created_at",
			},
			Desc: filter.Order == "desc",
		}).
		Order("id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&topups).Error

	if err != nil {
		return nil, 0, err
	}

	return topups, totalItems, nil
}

func (r *TopupRepository) FindByIDAndUserID(
	ctx context.Context,
	id int64,
	userID int64,
) (*domain.Topup, error) {

	var topup domain.Topup

	err := r.db.WithContext(ctx).
		Where(
			"id = ? AND user_id = ?",
			id,
			userID,
		).
		First(&topup).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrTopupNotFound
	}

	if err != nil {
		return nil, err
	}

	return &topup, nil
}

func applyAdminTopupFilters(
	query *gorm.DB,
	filter domain.AdminTopupFilter,
) *gorm.DB {

	if filter.Status != "" {
		query = query.Where(
			"topups.status = ?",
			filter.Status,
		)
	}

	if filter.Search != "" {

		search := "%" + filter.Search + "%"

		query = query.Where(
			`(
				users.name ILIKE ?
				OR users.email ILIKE ?
				OR topups.transfer_reference ILIKE ?
			)`,
			search,
			search,
			search,
		)
	}

	return query
}

func (r *TopupRepository) FindAll(
	ctx context.Context,
	filter domain.AdminTopupFilter,
) ([]domain.Topup, int64, error) {

	topups := make([]domain.Topup, 0)
	var totalItems int64

	// 1. Build base query
	query := r.db.WithContext(ctx).
		Model(&domain.Topup{}).
		Joins(`
			JOIN users
			ON users.id = topups.user_id
		`)

	// 2. Apply filters
	query = applyAdminTopupFilters(
		query,
		filter,
	)

	// 3. Count matching records
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// 4. Retrieve paginated data
	err := query.
		Select("topups.*").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email")
		}).
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Table: "topups",
				Name:  "created_at",
			},
			Desc: filter.Order == "desc",
		}).
		Order("topups.id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&topups).Error

	if err != nil {
		return nil, 0, err
	}

	return topups, totalItems, nil
}

func (r *TopupRepository) FindByID(
	ctx context.Context,
	id int64,
) (*domain.Topup, error) {

	var topup domain.Topup

	err := r.db.WithContext(ctx).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email")
		}).
		First(&topup, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrTopupNotFound
	}

	if err != nil {
		return nil, err
	}

	return &topup, nil
}

func lockPendingTopup(
	tx *gorm.DB,
	topupID int64,
) (*domain.Topup, error) {

	var topup domain.Topup

	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).First(&topup, topupID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrTopupNotFound
	}

	if err != nil {
		return nil, err
	}

	if topup.Status != domain.TopupStatusPending {
		return nil, domain.ErrTopupAlreadyProcessed
	}

	return &topup, nil
}

func (r *TopupRepository) Approve(
	ctx context.Context,
	topupID int64,
	adminID int64,
) (*domain.Topup, error) {

	var result domain.Topup

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Lock and validate pending topup
			topup, err := lockPendingTopup(tx, topupID)

			if err != nil {
				return err
			}

			// 2. Lock customer record
			var user domain.User

			err = tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&user, topup.UserID).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			}

			if err != nil {
				return err
			}

			// 3. Update topup status
			now := time.Now().UTC()

			update := tx.Model(&domain.Topup{}).
				Where(
					"id = ? AND status = ?",
					topup.ID,
					domain.TopupStatusPending,
				).
				Updates(map[string]any{
					"status":           domain.TopupStatusApproved,
					"verified_by":      adminID,
					"verified_at":      now,
					"rejection_reason": nil,
				})

			if update.Error != nil {
				var pgErr *pgconn.PgError

				if errors.As(update.Error, &pgErr) &&
					pgErr.Code == "23505" &&
					pgErr.ConstraintName == "idx_approved_transfer" {

					return domain.ErrTransferAlreadyCredited
				}

				return update.Error
			}

			if update.RowsAffected != 1 {
				return domain.ErrTopupAlreadyProcessed
			}

			// 4. Increase customer balance atomically
			balanceUpdate := tx.Model(&domain.User{}).
				Where("id = ?", user.ID).
				Update(
					"deposit_amount",
					gorm.Expr(
						"deposit_amount + ?",
						topup.Amount,
					),
				)

			if balanceUpdate.Error != nil {
				return balanceUpdate.Error
			}

			if balanceUpdate.RowsAffected != 1 {
				return domain.ErrUserNotFound
			}

			// 5. Retrieve updated topup
			return tx.Preload(
				"User",
				func(db *gorm.DB) *gorm.DB {
					return db.Select("id", "name", "email")
				},
			).First(&result, topup.ID).Error
		},
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *TopupRepository) Reject(
	ctx context.Context,
	topupID int64,
	adminID int64,
	reason string,
) (*domain.Topup, error) {

	var result domain.Topup

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Lock and validate pending topup
			topup, err := lockPendingTopup(tx, topupID)

			if err != nil {
				return err
			}

			// 2. Update status
			now := time.Now().UTC()

			update := tx.Model(&domain.Topup{}).
				Where(
					"id = ? AND status = ?",
					topup.ID,
					domain.TopupStatusPending,
				).
				Updates(map[string]any{
					"status":           domain.TopupStatusRejected,
					"verified_by":      adminID,
					"verified_at":      now,
					"rejection_reason": reason,
				})

			if update.Error != nil {
				return update.Error
			}

			if update.RowsAffected != 1 {
				return domain.ErrTopupAlreadyProcessed
			}

			// 3. Retrieve updated topup
			return tx.Preload(
				"User",
				func(db *gorm.DB) *gorm.DB {
					return db.Select("id", "name", "email")
				},
			).First(&result, topup.ID).Error
		},
	)

	if err != nil {
		return nil, err
	}

	return &result, nil
}
