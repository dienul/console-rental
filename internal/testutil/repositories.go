// Package testutil provides repository doubles shared by service and HTTP tests.
package testutil

import (
	"context"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/external/rawg"

	"github.com/stretchr/testify/mock"
)

type ConsoleRepository struct {
	mock.Mock
}

var _ domain.ConsoleRepository = (*ConsoleRepository)(nil)

func (m *ConsoleRepository) Create(ctx context.Context, console *domain.Console) error {
	args := m.Called(ctx, console)

	return args.Error(0)
}

func (m *ConsoleRepository) FindBySerialNumber(ctx context.Context, serialNumber string) (*domain.Console, error) {
	args := m.Called(ctx, serialNumber)
	value := mockResult[*domain.Console](args)

	return value, args.Error(1)
}

func (m *ConsoleRepository) Update(ctx context.Context, id int64, serialNumber string, securityDeposit int64) (*domain.Console, error) {
	args := m.Called(ctx, id, serialNumber, securityDeposit)
	value := mockResult[*domain.Console](args)

	return value, args.Error(1)
}

func (m *ConsoleRepository) FindAll(ctx context.Context, filter domain.ConsoleFilter) ([]domain.Console, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.Console](args)

	return value, args.Get(1).(int64), args.Error(2)
}

func (m *ConsoleRepository) FindByID(ctx context.Context, id int64) (*domain.ConsoleWithPlans, error) {
	args := m.Called(ctx, id)
	value := mockResult[*domain.ConsoleWithPlans](args)

	return value, args.Error(1)
}

type PlatformRepository struct{ mock.Mock }

var _ domain.PlatformRepository = (*PlatformRepository)(nil)

func (m *PlatformRepository) GetImportedRAWGIDs(ctx context.Context) ([]int, error) {
	args := m.Called(ctx)
	value := mockResult[[]int](args)

	return value, args.Error(1)
}

func (m *PlatformRepository) FindByRAWGID(ctx context.Context, rawgID int) (*domain.Platform, error) {
	args := m.Called(ctx, rawgID)
	value := mockResult[*domain.Platform](args)

	return value, args.Error(1)
}

func (m *PlatformRepository) Create(ctx context.Context, platform *domain.Platform) error {
	args := m.Called(ctx, platform)

	return args.Error(0)
}

func (m *PlatformRepository) FindAll(ctx context.Context, filter domain.PlatformFilter) ([]domain.PlatformWithStock, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.PlatformWithStock](args)

	return value, args.Get(1).(int64), args.Error(2)
}

func (m *PlatformRepository) FindByID(ctx context.Context, id int64) (*domain.PlatformWithStock, error) {
	args := m.Called(ctx, id)
	value := mockResult[*domain.PlatformWithStock](args)

	return value, args.Error(1)
}

type RentalRepository struct{ mock.Mock }

var _ domain.RentalRepository = (*RentalRepository)(nil)

func (m *RentalRepository) Create(ctx context.Context, userID int64, consoleID int64, rentalPlanID int64) (*domain.CreateRentalResult, error) {
	args := m.Called(ctx, userID, consoleID, rentalPlanID)
	value := mockResult[*domain.CreateRentalResult](args)

	return value, args.Error(1)
}

func (m *RentalRepository) FindAllByUserID(ctx context.Context, filter domain.CustomerRentalFilter) ([]domain.Rental, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.Rental](args)

	return value, args.Get(1).(int64), args.Error(2)
}
func (m *RentalRepository) FindByIDAndUserID(ctx context.Context, rentalID int64, userID int64) (*domain.Rental, error) {
	args := m.Called(ctx, rentalID, userID)
	value := mockResult[*domain.Rental](args)

	return value, args.Error(1)
}
func (m *RentalRepository) FindAll(ctx context.Context, filter domain.AdminRentalFilter) ([]domain.Rental, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.Rental](args)

	return value, args.Get(1).(int64), args.Error(2)
}
func (m *RentalRepository) FindByID(ctx context.Context, rentalID int64) (*domain.Rental, error) {
	args := m.Called(ctx, rentalID)
	value := mockResult[*domain.Rental](args)

	return value, args.Error(1)
}

func (m *RentalRepository) Return(ctx context.Context, rentalID int64, adminID int64) (*domain.ReturnRentalResult, error) {
	args := m.Called(ctx, rentalID, adminID)
	value := mockResult[*domain.ReturnRentalResult](args)

	return value, args.Error(1)
}

type RentalPlanRepository struct{ mock.Mock }

var _ domain.RentalPlanRepository = (*RentalPlanRepository)(nil)

func (m *RentalPlanRepository) Create(ctx context.Context, plan *domain.RentalPlan) error {
	args := m.Called(ctx, plan)
	return args.Error(0)
}

func (m *RentalPlanRepository) FindByPlatformAndDuration(ctx context.Context, platformID int64, durationDays int) (*domain.RentalPlan, error) {
	args := m.Called(ctx, platformID, durationDays)
	value := mockResult[*domain.RentalPlan](args)

	return value, args.Error(1)
}

func (m *RentalPlanRepository) UpdatePrice(ctx context.Context, id int64, price int64) (*domain.RentalPlan, error) {
	args := m.Called(ctx, id, price)
	value := mockResult[*domain.RentalPlan](args)

	return value, args.Error(1)
}

func (m *RentalPlanRepository) UpdateStatus(ctx context.Context, id int64, isActive bool) (*domain.RentalPlan, error) {
	args := m.Called(ctx, id, isActive)
	value := mockResult[*domain.RentalPlan](args)

	return value, args.Error(1)
}

func (m *RentalPlanRepository) FindActiveByPlatformID(ctx context.Context, platformID int64) ([]domain.RentalPlan, error) {
	args := m.Called(ctx, platformID)
	value := mockResult[[]domain.RentalPlan](args)

	return value, args.Error(1)
}

type TopupRepository struct{ mock.Mock }

var _ domain.TopupRepository = (*TopupRepository)(nil)

func (m *TopupRepository) Create(ctx context.Context, topup *domain.Topup) error {
	args := m.Called(ctx, topup)
	return args.Error(0)
}

func (m *TopupRepository) FindAllByUserID(ctx context.Context, filter domain.CustomerTopupFilter) ([]domain.Topup, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.Topup](args)

	return value, args.Get(1).(int64), args.Error(2)
}

func (m *TopupRepository) FindByIDAndUserID(ctx context.Context, id int64, userID int64) (*domain.Topup, error) {
	args := m.Called(ctx, id, userID)
	value := mockResult[*domain.Topup](args)
	return value, args.Error(1)
}

func (m *TopupRepository) FindAll(ctx context.Context, filter domain.AdminTopupFilter) ([]domain.Topup, int64, error) {
	args := m.Called(ctx, filter)
	value := mockResult[[]domain.Topup](args)

	return value, args.Get(1).(int64), args.Error(2)
}

func (m *TopupRepository) FindByID(ctx context.Context, id int64) (*domain.Topup, error) {
	args := m.Called(ctx, id)
	value := mockResult[*domain.Topup](args)

	return value, args.Error(1)
}

func (m *TopupRepository) Approve(ctx context.Context, topupID int64, adminID int64) (*domain.Topup, error) {
	args := m.Called(ctx, topupID, adminID)
	value := mockResult[*domain.Topup](args)

	return value, args.Error(1)
}

func (m *TopupRepository) Reject(ctx context.Context, topupID int64, adminID int64, reason string) (*domain.Topup, error) {
	args := m.Called(ctx, topupID, adminID, reason)
	value := mockResult[*domain.Topup](args)

	return value, args.Error(1)
}

type UserRepository struct{ mock.Mock }

var _ domain.UserRepository = (*UserRepository)(nil)

func (m *UserRepository) Create(ctx context.Context, user *domain.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	value := mockResult[*domain.User](args)

	return value, args.Error(1)
}

func (m *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	args := m.Called(ctx, id)
	value := mockResult[*domain.User](args)

	return value, args.Error(1)
}

type RAWGClient struct{ mock.Mock }

func (m *RAWGClient) GetParentPlatforms(ctx context.Context) (*rawg.ParentPlatformsResponse, error) {
	args := m.Called(ctx)
	value := mockResult[*rawg.ParentPlatformsResponse](args)

	return value, args.Error(1)
}

func mockResult[T any](args mock.Arguments) T {
	if args.Get(0) == nil {
		var zero T
		return zero
	}

	return args.Get(0).(T)
}
