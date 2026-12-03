package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RentalPlanRepository struct {
	db *gorm.DB
}

func NewRentalPlanRepository(
	db *gorm.DB,
) *RentalPlanRepository {

	return &RentalPlanRepository{
		db: db,
	}
}

var _ domain.RentalPlanRepository = (*RentalPlanRepository)(nil)

func (r *RentalPlanRepository) Create(
	ctx context.Context,
	plan *domain.RentalPlan,
) error {

	err := r.db.WithContext(ctx).
		Create(plan).Error

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" {

			return domain.ErrRentalPlanAlreadyExists
		}

		return err
	}

	return nil
}

func (r *RentalPlanRepository) FindByPlatformAndDuration(
	ctx context.Context,
	platformID int64,
	durationDays int,
) (*domain.RentalPlan, error) {

	var plan domain.RentalPlan

	err := r.db.WithContext(ctx).
		Where(
			"platform_id = ? AND duration_days = ?",
			platformID,
			durationDays,
		).
		First(&plan).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrRentalPlanNotFound
	}

	if err != nil {
		return nil, err
	}

	return &plan, nil
}

func (r *RentalPlanRepository) updateFields(
	ctx context.Context,
	id int64,
	fields map[string]any,
) (*domain.RentalPlan, error) {

	var plan domain.RentalPlan

	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {

			// 1. Find and lock rental plan
			err := tx.Clauses(clause.Locking{
				Strength: "UPDATE",
			}).First(&plan, id).Error

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrRentalPlanNotFound
			}

			if err != nil {
				return err
			}

			// 2. Update allowed fields
			if err := tx.Model(&plan).
				Updates(fields).Error; err != nil {
				return err
			}

			// 3. Retrieve updated plan
			return tx.Preload("Platform").
				First(&plan, id).Error
		},
	)

	if err != nil {
		return nil, err
	}

	return &plan, nil
}

func (r *RentalPlanRepository) UpdatePrice(
	ctx context.Context,
	id int64,
	price int64,
) (*domain.RentalPlan, error) {

	return r.updateFields(
		ctx,
		id,
		map[string]any{
			"price": price,
		},
	)
}

func (r *RentalPlanRepository) UpdateStatus(
	ctx context.Context,
	id int64,
	isActive bool,
) (*domain.RentalPlan, error) {

	return r.updateFields(
		ctx,
		id,
		map[string]any{
			"is_active": isActive,
		},
	)
}

func (r *RentalPlanRepository) FindActiveByPlatformID(
	ctx context.Context,
	platformID int64,
) ([]domain.RentalPlan, error) {

	plans := make([]domain.RentalPlan, 0)

	err := r.db.WithContext(ctx).
		Where(
			"platform_id = ? AND is_active = ?",
			platformID,
			true,
		).
		Order("duration_days ASC").
		Find(&plans).Error

	if err != nil {
		return nil, err
	}

	return plans, nil
}
