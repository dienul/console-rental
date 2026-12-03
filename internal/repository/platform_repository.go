package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *PlatformRepository) FindAll(
	ctx context.Context,
	filter domain.PlatformFilter,
) ([]domain.PlatformWithStock, int64, error) {

	platforms := make([]domain.PlatformWithStock, 0)
	var totalItems int64

	// Count matching platforms
	countQuery := r.db.WithContext(ctx).
		Model(&domain.Platform{})

	countQuery = applyPlatformFilters(
		countQuery,
		filter,
	)

	if err := countQuery.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	// Retrieve platform data with stock
	query := r.stockQuery(ctx)

	query = applyPlatformFilters(query, filter)

	sortColumn := "created_at"

	if filter.Sort == "name" {
		sortColumn = "name"
	}

	err := query.
		Order(clause.OrderByColumn{
			Column: clause.Column{
				Table: "platforms",
				Name:  sortColumn,
			},
			Desc: filter.Order == "desc",
		}).
		Order("platforms.id DESC").
		Limit(filter.Limit).
		Offset(filter.Offset).
		Scan(&platforms).Error

	if err != nil {
		return nil, 0, err
	}

	return platforms, totalItems, nil
}

func (r *PlatformRepository) FindByID(
	ctx context.Context,
	id int64,
) (*domain.PlatformWithStock, error) {

	var platform domain.PlatformWithStock

	result := r.stockQuery(ctx).
		Where("platforms.id = ?", id).
		Scan(&platform)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, domain.ErrPlatformNotFound
	}

	return &platform, nil
}

func applyPlatformFilters(
	query *gorm.DB,
	filter domain.PlatformFilter,
) *gorm.DB {

	if filter.Search != "" {
		query = query.Where(
			"platforms.name ILIKE ?",
			"%"+filter.Search+"%",
		)
	}

	if filter.Category != "" {
		query = query.Where(
			"platforms.category = ?",
			filter.Category,
		)
	}

	return query
}

func (r *PlatformRepository) stockQuery(ctx context.Context) *gorm.DB {

	return r.db.WithContext(ctx).
		Table("platforms").
		Select(`
			platforms.*,
			COUNT(consoles.id) AS total_units,
			COUNT(consoles.id) FILTER (
				WHERE consoles.availability = true
			) AS available_units
		`).
		Joins(`
			LEFT JOIN consoles
			ON consoles.platform_id = platforms.id
		`).
		Group("platforms.id")
}
