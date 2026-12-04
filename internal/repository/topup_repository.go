package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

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
