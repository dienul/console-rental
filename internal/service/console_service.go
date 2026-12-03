package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"game-console-rental/internal/domain"
)

type ConsoleService struct {
	consoleRepo  domain.ConsoleRepository
	platformRepo domain.PlatformRepository
}

func NewConsoleService(
	consoleRepo domain.ConsoleRepository,
	platformRepo domain.PlatformRepository,
) *ConsoleService {

	return &ConsoleService{
		consoleRepo:  consoleRepo,
		platformRepo: platformRepo,
	}
}

func (s *ConsoleService) CreateConsole(
	ctx context.Context,
	platformID int64,
	serialNumber string,
	securityDeposit int64,
) (*domain.Console, error) {

	// 1. Normalize serial number
	serialNumber = strings.ToUpper(
		strings.TrimSpace(serialNumber),
	)

	// 2. Validate input
	if platformID <= 0 ||
		serialNumber == "" ||
		utf8.RuneCountInString(serialNumber) > 100 ||
		securityDeposit <= 0 {

		return nil, domain.ErrInvalidConsoleInput
	}

	// 3. Check platform existence
	platform, err := s.platformRepo.FindByID(
		ctx,
		platformID,
	)

	if err != nil {
		return nil, err
	}

	// 4. Check duplicate serial number
	_, err = s.consoleRepo.FindBySerialNumber(
		ctx,
		serialNumber,
	)

	if err == nil {
		return nil, domain.ErrSerialNumberAlreadyExists
	}

	if !errors.Is(err, domain.ErrConsoleNotFound) {
		return nil, err
	}

	// 5. Create console entity
	console := &domain.Console{
		PlatformID:      platformID,
		SerialNumber:    serialNumber,
		Availability:    true,
		SecurityDeposit: securityDeposit,
	}

	// 6. Save console
	if err := s.consoleRepo.Create(
		ctx,
		console,
	); err != nil {
		return nil, err
	}

	// 7. Populate platform information for response
	console.Platform = platform.Platform

	return console, nil
}

func (s *ConsoleService) UpdateConsole(
	ctx context.Context,
	id int64,
	serialNumber string,
	securityDeposit int64,
) (*domain.Console, error) {

	// 1. Normalize serial number
	serialNumber = strings.ToUpper(
		strings.TrimSpace(serialNumber),
	)

	// 2. Validate input
	if id <= 0 ||
		serialNumber == "" ||
		utf8.RuneCountInString(serialNumber) > 100 ||
		securityDeposit <= 0 {

		return nil, domain.ErrInvalidConsoleInput
	}

	// 3. Update console atomically
	return s.consoleRepo.Update(
		ctx,
		id,
		serialNumber,
		securityDeposit,
	)
}
