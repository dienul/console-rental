package service

import (
	"context"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/pagination"
	"strings"
	"time"

	"game-console-rental/internal/domain"
)

type RentalService struct {
	rentalRepo domain.RentalRepository
}

func NewRentalService(
	rentalRepo domain.RentalRepository,
) *RentalService {

	return &RentalService{
		rentalRepo: rentalRepo,
	}
}

func (s *RentalService) CreateRental(
	ctx context.Context,
	userID int64,
	consoleID int64,
	rentalPlanID int64,
) (*domain.CreateRentalResult, error) {

	if userID <= 0 ||
		consoleID <= 0 ||
		rentalPlanID <= 0 {

		return nil, domain.ErrInvalidRentalInput
	}

	return s.rentalRepo.Create(
		ctx,
		userID,
		consoleID,
		rentalPlanID,
	)
}

func (s *RentalService) GetCustomerRentals(
	ctx context.Context,
	userID int64,
	req dto.ListCustomerRentalRequest,
	now time.Time,
) ([]domain.Rental, pagination.Result, error) {

	// 1. Validate input
	if userID <= 0 || req.PlatformID < 0 {
		return nil, pagination.Result{},
			domain.ErrInvalidRentalInput
	}

	// 2. Validate pagination
	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 3. Normalize status
	status := strings.ToLower(
		strings.TrimSpace(req.Status),
	)

	// 4. Validate rental status
	switch status {
	case "",
		domain.RentalStatusRented,
		domain.RentalStatusOverdue,
		domain.RentalStatusReturned:

		// Valid status

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidRentalStatus
	}

	// 5. Validate sort order
	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// 6. Prevent offset overflow
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 7. Build repository filter
	filter := domain.CustomerRentalFilter{
		UserID:     userID,
		PlatformID: req.PlatformID,
		Status:     status,
		Order:      req.Order,
		Limit:      params.Limit,
		Offset:     params.Offset(),
		Now:        now,
	}

	// 8. Retrieve rental history
	rentals, totalItems, err :=
		s.rentalRepo.FindAllByUserID(ctx, filter)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	// 9. Calculate pagination metadata
	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return rentals, meta, nil
}

func (s *RentalService) GetCustomerRentalDetail(
	ctx context.Context,
	userID int64,
	rentalID int64,
) (*domain.Rental, error) {

	if userID <= 0 || rentalID <= 0 {
		return nil, domain.ErrInvalidRentalInput
	}

	return s.rentalRepo.FindByIDAndUserID(
		ctx,
		rentalID,
		userID,
	)
}

func (s *RentalService) GetAdminRentals(
	ctx context.Context,
	req dto.ListAdminRentalRequest,
	now time.Time,
) ([]domain.Rental, pagination.Result, error) {

	// 1. Validate platform ID
	if req.PlatformID < 0 {
		return nil, pagination.Result{},
			domain.ErrInvalidRentalInput
	}

	// 2. Validate pagination
	params := pagination.Params{
		Page:  req.Page,
		Limit: req.Limit,
	}

	if !params.IsValid() {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 3. Normalize input
	search := strings.TrimSpace(req.Search)

	status := strings.ToLower(
		strings.TrimSpace(req.Status),
	)

	// 4. Validate status
	switch status {
	case "",
		domain.RentalStatusRented,
		domain.RentalStatusOverdue,
		domain.RentalStatusReturned:

		// Valid status

	default:
		return nil, pagination.Result{},
			domain.ErrInvalidRentalStatus
	}

	// 5. Validate sort order
	if req.Order != "asc" && req.Order != "desc" {
		return nil, pagination.Result{},
			domain.ErrInvalidOrder
	}

	// 6. Prevent offset overflow
	maxInt := int(^uint(0) >> 1)

	if params.Page-1 > maxInt/params.Limit {
		return nil, pagination.Result{},
			domain.ErrInvalidPagination
	}

	// 7. Build repository filter
	filter := domain.AdminRentalFilter{
		Search:     search,
		PlatformID: req.PlatformID,
		Status:     status,
		Order:      req.Order,
		Limit:      params.Limit,
		Offset:     params.Offset(),
		Now:        now,
	}

	// 8. Retrieve rental records
	rentals, totalItems, err :=
		s.rentalRepo.FindAll(ctx, filter)

	if err != nil {
		return nil, pagination.Result{}, err
	}

	// 9. Calculate pagination metadata
	meta := pagination.NewResult(
		params,
		totalItems,
	)

	return rentals, meta, nil
}

func (s *RentalService) GetAdminRentalDetail(
	ctx context.Context,
	rentalID int64,
) (*domain.Rental, error) {

	if rentalID <= 0 {
		return nil, domain.ErrInvalidRentalInput
	}

	return s.rentalRepo.FindByID(
		ctx,
		rentalID,
	)
}

func (s *RentalService) ReturnRental(
	ctx context.Context,
	rentalID int64,
	adminID int64,
) (*domain.ReturnRentalResult, error) {

	if rentalID <= 0 || adminID <= 0 {
		return nil, domain.ErrInvalidRentalInput
	}

	return s.rentalRepo.Return(
		ctx,
		rentalID,
		adminID,
	)
}
