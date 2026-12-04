package repository

import (
	"context"

	"game-console-rental/internal/domain"

	"gorm.io/gorm"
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
