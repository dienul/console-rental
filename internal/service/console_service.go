package service

import (
	"context"
	"errors"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/pagination"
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

func (s *ConsoleService) GetConsoles(
	ctx context.Context,
	req dto.ListConsoleRequest,
) ([]domain.Console, pagination.Result, error) {

	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	search := strings.TrimSpace(req.Search)

	category := strings.ToLower(
		strings.TrimSpace(req.Category),
	)

	switch category {
	case "":
		// No category filter

	case "playstation":
		category = domain.CategoryPlayStation

	case "xbox":
		category = domain.CategoryXbox

	case "nintendo":
		category = domain.CategoryNintendo

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidCategory
	}

	if req.PlatformID < 0 {
		return nil, pagination.Result{},
			domain.ErrInvalidConsoleInput
	}

	if req.Sort != "created_at" &&
		req.Sort != "security_deposit" {

		return nil, pagination.Result{},
			domain.ErrInvalidSort
	}

	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// Prevent offset overflow
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	filter := domain.ConsoleFilter{
		Search:       search,
		PlatformID:   req.PlatformID,
		Category:     category,
		Availability: req.Availability,
		Sort:         req.Sort,
		Order:        req.Order,
		Limit:        params.Limit,
		Offset:       params.Offset(),
	}

	consoles, totalItems, err :=
		s.consoleRepo.FindAll(ctx, filter)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return consoles, meta, nil
}

func (s *ConsoleService) GetConsoleDetail(
	ctx context.Context,
	id int64,
) (*domain.ConsoleWithPlans, error) {

	if id <= 0 {
		return nil, domain.ErrInvalidConsoleInput
	}

	return s.consoleRepo.FindByID(ctx, id)
}
