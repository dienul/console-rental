package repository

import (
	"context"

	"game-console-rental/internal/domain"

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
