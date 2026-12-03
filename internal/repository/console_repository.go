package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConsoleRepository struct {
	db *gorm.DB
}

func NewConsoleRepository(
	db *gorm.DB,
) *ConsoleRepository {
	return &ConsoleRepository{
		db: db,
	}
}

var _ domain.ConsoleRepository = (*ConsoleRepository)(nil)

func (r *ConsoleRepository) Create(
	ctx context.Context,
	console *domain.Console,
) error {

	err := r.db.WithContext(ctx).
		Create(console).Error

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" {
			return domain.ErrSerialNumberAlreadyExists
		}

		return err
	}

	return nil
}

func (r *ConsoleRepository) FindBySerialNumber(
	ctx context.Context,
	serialNumber string,
) (*domain.Console, error) {

	var console domain.Console

	err := r.db.WithContext(ctx).
		Where("serial_number = ?", serialNumber).
		First(&console).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrConsoleNotFound
	}

	if err != nil {
		return nil, err
	}

	return &console, nil
}

func (r *ConsoleRepository) Update(
	ctx context.Context,
	id int64,
	serialNumber string,
	securityDeposit int64,
) (*domain.Console, error) {

	var console domain.Console

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Find and lock console
			err := tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&console, id).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrConsoleNotFound
			}

			if err != nil {
				return err
			}

			// 2. Check availability
			if !console.Availability {
				return domain.ErrConsoleCurrentlyRented
			}

			// 3. Update allowed fields
			err = tx.Model(&console).
				Where("availability = ?", true).
				Updates(map[string]any{
					"serial_number":    serialNumber,
					"security_deposit": securityDeposit,
				}).Error

			if err != nil {
				var pgErr *pgconn.PgError

				if errors.As(err, &pgErr) &&
					pgErr.Code == "23505" {
					return domain.ErrSerialNumberAlreadyExists
				}

				return err
			}

			// 4. Retrieve updated console and platform
			return tx.Preload("Platform").
				First(&console, id).Error
		},
	)

	if err != nil {
		return nil, err
	}

	return &console, nil
}

func (r *ConsoleRepository) FindAll(
	ctx context.Context,
	filter domain.ConsoleFilter,
) ([]domain.Console, int64, error) {

	consoles := make([]domain.Console, 0)
	var totalItems int64

	// 1. Build base query
	query := r.db.WithContext(ctx).
		Model(&domain.Console{}).
		Joins(`
			JOIN platforms
			ON platforms.id = consoles.platform_id
		`)

	// 2. Apply filters
	query = applyConsoleFilters(query, filter)

	// 3. Count matching data
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// 4. Determine safe sort column
	sortColumn := "created_at"

	if filter.Sort == "security_deposit" {
		sortColumn = "security_deposit"
	}

	// 5. Retrieve paginated data
	err := query.
		Select("consoles.*").
		Preload("Platform").
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Table: "consoles",
				Name:  sortColumn,
			},
			Desc: filter.Order == "desc",
		}).
		Order("consoles.id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Find(&consoles).Error

	if err != nil {
		return nil, 0, err
	}

	return consoles, totalItems, nil
}

func (r *ConsoleRepository) FindByID(
	ctx context.Context,
	id int64,
) (*domain.ConsoleWithPlans, error) {

	var console domain.Console

	// 1. Find console with platform
	err := r.db.WithContext(ctx).
		Preload("Platform").
		First(&console, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrConsoleNotFound
	}

	if err != nil {
		return nil, err
	}

	// 2. Find active rental plans
	plans := make([]domain.RentalPlan, 0)

	err = r.db.WithContext(ctx).
		Where(
			"platform_id = ? AND is_active = ?",
			console.PlatformID,
			true,
		).
		Order("duration_days ASC").
		Find(&plans).Error

	if err != nil {
		return nil, err
	}

	// 3. Combine results
	return &domain.ConsoleWithPlans{
		Console:     console,
		RentalPlans: plans,
	}, nil
}

func applyConsoleFilters(
	query *gorm.DB,
	filter domain.ConsoleFilter,
) *gorm.DB {

	if filter.Search != "" {
		query = query.Where(
			"platforms.name ILIKE ?",
			"%"+filter.Search+"%",
		)
	}

	if filter.PlatformID > 0 {
		query = query.Where(
			"consoles.platform_id = ?",
			filter.PlatformID,
		)
	}

	if filter.Category != "" {
		query = query.Where(
			"platforms.category = ?",
			filter.Category,
		)
	}

	if filter.Availability != nil {
		query = query.Where(
			"consoles.availability = ?",
			*filter.Availability,
		)
	}

	return query
}
