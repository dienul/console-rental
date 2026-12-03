package service

import (
	"context"
	"errors"

	"game-console-rental/internal/domain"
)

type RentalPlanService struct {
	rentalPlanRepo domain.RentalPlanRepository
	platformRepo   domain.PlatformRepository
}

func NewRentalPlanService(
	rentalPlanRepo domain.RentalPlanRepository,
	platformRepo domain.PlatformRepository,
) *RentalPlanService {

	return &RentalPlanService{
		rentalPlanRepo: rentalPlanRepo,
		platformRepo:   platformRepo,
	}
}

func (s *RentalPlanService) CreateRentalPlan(
	ctx context.Context,
	platformID int64,
	durationDays int,
	price int64,
) (*domain.RentalPlan, error) {

	// 1. Validate input
	if platformID <= 0 || price <= 0 {
		return nil, domain.ErrInvalidRentalPlanInput
	}

	// 2. Determine plan name
	name, err := getRentalPlanName(durationDays)
	if err != nil {
		return nil, err
	}

	// 3. Check platform existence
	platform, err := s.platformRepo.FindByID(
		ctx,
		platformID,
	)

	if err != nil {
		return nil, err
	}

	// 4. Check duplicate rental plan
	_, err = s.rentalPlanRepo.FindByPlatformAndDuration(
		ctx,
		platformID,
		durationDays,
	)

	if err == nil {
		return nil, domain.ErrRentalPlanAlreadyExists
	}

	if !errors.Is(err, domain.ErrRentalPlanNotFound) {
		return nil, err
	}

	// 5. Create rental plan entity
	plan := &domain.RentalPlan{
		PlatformID:   platformID,
		Name:         name,
		DurationDays: durationDays,
		Price:        price,
		IsActive:     true,
	}

	// 6. Save to database
	if err := s.rentalPlanRepo.Create(
		ctx,
		plan,
	); err != nil {
		return nil, err
	}

	// 7. Populate platform relationship
	plan.Platform = platform.Platform

	return plan, nil
}

func (s *RentalPlanService) UpdateRentalPlanPrice(
	ctx context.Context,
	id int64,
	price int64,
) (*domain.RentalPlan, error) {

	if id <= 0 || price <= 0 {
		return nil, domain.ErrInvalidRentalPlanInput
	}

	return s.rentalPlanRepo.UpdatePrice(
		ctx,
		id,
		price,
	)
}

func (s *RentalPlanService) UpdateRentalPlanStatus(
	ctx context.Context,
	id int64,
	isActive bool,
) (*domain.RentalPlan, error) {

	if id <= 0 {
		return nil, domain.ErrInvalidRentalPlanInput
	}

	return s.rentalPlanRepo.UpdateStatus(
		ctx,
		id,
		isActive,
	)
}

func (s *RentalPlanService) GetActiveRentalPlans(
	ctx context.Context,
	platformID int64,
) ([]domain.RentalPlan, error) {

	// 1. Validate platform ID
	if platformID <= 0 {
		return nil, domain.ErrInvalidRentalPlanInput
	}

	// 2. Check platform existence
	_, err := s.platformRepo.FindByID(
		ctx,
		platformID,
	)

	if err != nil {
		return nil, err
	}

	// 3. Retrieve active rental plans
	return s.rentalPlanRepo.FindActiveByPlatformID(
		ctx,
		platformID,
	)
}

func getRentalPlanName(durationDays int) (string, error) {

	switch durationDays {
	case 7:
		return domain.PlanWeekly, nil

	case 30:
		return domain.PlanMonthly, nil

	case 365:
		return domain.PlanYearly, nil

	default:
		return "", domain.ErrInvalidRentalPlanInput
	}
}
