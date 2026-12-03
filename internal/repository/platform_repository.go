package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type PlatformRepository struct {
	db *gorm.DB
}

func NewPlatformRepository(
	db *gorm.DB,
) *PlatformRepository {
	return &PlatformRepository{
		db: db,
	}
}

var _ domain.PlatformRepository = (*PlatformRepository)(nil)

func (r *PlatformRepository) GetImportedRAWGIDs(
	ctx context.Context,
) ([]int, error) {

	ids := make([]int, 0)

	err := r.db.WithContext(ctx).
		Model(&domain.Platform{}).
		Pluck("rawg_platform_id", &ids).Error

	if err != nil {
		return nil, err
	}

	return ids, nil
}

func (r *PlatformRepository) FindByRAWGID(
	ctx context.Context,
	rawgID int,
) (*domain.Platform, error) {

	var platform domain.Platform

	err := r.db.WithContext(ctx).
		Where("rawg_platform_id = ?", rawgID).
		First(&platform).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrPlatformNotFound
	}

	if err != nil {
		return nil, err
	}

	return &platform, nil
}

func (r *PlatformRepository) Create(
	ctx context.Context,
	platform *domain.Platform,
) error {

	err := r.db.WithContext(ctx).
		Create(platform).Error

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" {
			return domain.ErrPlatformAlreadyImported
		}

		return err
	}

	return nil
}
