package repository

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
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
