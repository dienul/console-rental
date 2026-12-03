package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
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
