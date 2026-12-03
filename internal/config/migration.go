package config

import (
	"fmt"

	"game-console-rental/internal/domain"

	"gorm.io/gorm"
)

func MigrateDB(db *gorm.DB) error {
	err := db.AutoMigrate(
		&domain.User{},
		&domain.Platform{},
		&domain.Console{},
		&domain.RentalPlan{},
		&domain.Rental{},
		&domain.Topup{},
	)

	if err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	return nil
}
