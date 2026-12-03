package seed

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"game-console-rental/internal/auth"
	"game-console-rental/internal/config"
	"game-console-rental/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SeedAdmin(db *gorm.DB, cfg *config.Config) error {
	email := strings.ToLower(
		strings.TrimSpace(cfg.AdminEmail),
	)

	var existingAdmin domain.User

	err := db.Where("email = ?", email).
		First(&existingAdmin).Error

	if err == nil {
		if existingAdmin.Role != domain.RoleAdmin {
			return fmt.Errorf("admin email is already used by a non-admin account")
		}

		log.Println("Admin account already exists")
		return nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("failed to check admin account: %w", err)
	}

	if len(cfg.AdminPassword) < 8 || len(cfg.AdminPassword) > 72 {
		return fmt.Errorf("admin password must contain 8-72 bytes")
	}

	hashedPassword, err := auth.HashPassword(cfg.AdminPassword)
	if err != nil {
		return fmt.Errorf("failed to hash admin password: %w", err)
	}

	admin := domain.User{
		Name:          cfg.AdminName,
		Email:         email,
		Password:      hashedPassword,
		Role:          domain.RoleAdmin,
		DepositAmount: 0,
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "email"}},
		DoNothing: true,
	}).Create(&admin)

	if result.Error != nil {
		return fmt.Errorf("failed to create admin account: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		if err := db.Where("email = ?", email).
			First(&existingAdmin).Error; err != nil {
			return fmt.Errorf("failed to verify existing admin: %w", err)
		}

		if existingAdmin.Role != domain.RoleAdmin {
			return fmt.Errorf("admin email is already used by a non-admin account")
		}

		log.Println("Admin account already exists")
		return nil
	}

	log.Println("Admin account created successfully")

	return nil
}
