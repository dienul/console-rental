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
