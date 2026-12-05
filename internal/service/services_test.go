package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"game-console-rental/internal/auth"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/dto"
	"game-console-rental/internal/external/rawg"
	"game-console-rental/internal/service"
	"game-console-rental/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthService(t *testing.T) {
	t.Run("register_normalizes_and_hashes", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)
		svc := service.NewAuthService(repo, auth.NewJWTManager("test-key", 1))

		repo.On("FindByEmail", ctx, "user@example.test").Return(nil, domain.ErrUserNotFound).Once()

		// Hash bcrypt berubah tiap pemanggilan, jadi cocokkan isi pengguna dan verifikasi password.
		repo.On(
			"Create",
			ctx,
			mock.MatchedBy(func(user *domain.User) bool {
				return user.Name == "Customer" &&
					user.Role == domain.RoleCustomer &&
					user.DepositAmount == 0 &&
					auth.ComparePassword(user.Password, "password")
			}),
		).Return(nil).Once()

		user, err := svc.Register(
			ctx,
			" Customer ",
			" USER@example.test ",
			"password",
		)

		require.NoError(t, err)
		assert.Equal(t, "user@example.test", user.Email)
	})

	t.Run("duplicate_email", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewAuthService(repo, auth.NewJWTManager("test-key", 1))
		repo.On("FindByEmail", ctx, "user@example.test").Return(&domain.User{}, nil).Once()

		_, err := svc.Register(
			ctx,
			"Customer",
			"user@example.test",
			"password",
		)

		require.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
	})

	t.Run("bcrypt_byte_limit", func(t *testing.T) {
		svc := service.NewAuthService(new(testutil.UserRepository), auth.NewJWTManager("test-key", 1))
		password := strings.Repeat("\u00e9", 37)

		_, err := svc.Register(
			context.Background(),
			"Customer",
			"user@example.test",
			password,
		)

		require.ErrorIs(t, err, domain.ErrInvalidUserInput)
	})

	t.Run("login_returns_token", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		jwt := auth.NewJWTManager("test-key", 1)
		svc := service.NewAuthService(repo, jwt)

		hash, err := auth.HashPassword("password")
		require.NoError(t, err)

		user := &domain.User{ID: 7, Role: domain.RoleCustomer, Password: hash}
		repo.On("FindByEmail", ctx, "user@example.test").Return(user, nil).Once()

		_, token, seconds, err := svc.Login(ctx, " USER@example.test ", "password")

		require.NoError(t, err)
		claims, err := jwt.VerifyToken(token)

		require.NoError(t, err)
		assert.Equal(t, "7", claims.Subject)
		assert.EqualValues(t, 3600, seconds)
	})

	t.Run("wrong_password", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewAuthService(repo, auth.NewJWTManager("test-key", 1))

		hash, err := auth.HashPassword("password")
		require.NoError(t, err)

		user := &domain.User{ID: 7, Role: domain.RoleCustomer, Password: hash}
		repo.On("FindByEmail", ctx, "user@example.test").Return(user, nil).Once()

		_, _, _, err = svc.Login(ctx, "user@example.test", "incorrect")

		require.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("login_error_mapping", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewAuthService(repo, auth.NewJWTManager("test-key", 1))
		backend := errors.New("repository offline")
		repo.On("FindByEmail", ctx, "absent@example.test").Return(nil, domain.ErrUserNotFound).Once()
		repo.On("FindByEmail", ctx, "error@example.test").Return(nil, backend).Once()

		_, _, _, err := svc.Login(ctx, "absent@example.test", "password")
		require.ErrorIs(t, err, domain.ErrInvalidCredentials)

		_, _, _, err = svc.Login(ctx, "error@example.test", "password")
		require.ErrorIs(t, err, backend)
	})
}

func TestUserService(t *testing.T) {
	ctx := context.Background()
	repo := new(testutil.UserRepository)
	defer repo.AssertExpectations(t)

	svc := service.NewUserService(repo)
	want := &domain.User{ID: 7}
	repo.On("FindByID", ctx, int64(7)).Return(want, nil).Once()

	user, err := svc.GetProfile(ctx, 7)

	require.NoError(t, err)
	assert.Equal(t, want, user)
}

func TestUserServiceErrors(t *testing.T) {
	t.Run("invalid_id", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewUserService(repo)

		_, err := svc.GetProfile(ctx, 0)

		require.ErrorIs(t, err, domain.ErrInvalidUserInput)
	})

	t.Run("user_not_found", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewUserService(repo)

		repo.On("FindByID", ctx, int64(99)).Return(nil, domain.ErrUserNotFound).Once()

		_, err := svc.GetProfile(ctx, 99)

		require.ErrorIs(t, err, domain.ErrUserNotFound)
	})

	t.Run("repository_error", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.UserRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewUserService(repo)

		backend := errors.New("db failure")
		repo.On("FindByID", ctx, int64(100)).Return(nil, backend).Once()

		_, err := svc.GetProfile(ctx, 100)

		require.ErrorIs(t, err, backend)
	})
}

func TestPlatformService(t *testing.T) {
	t.Run("filter_and_pagination", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.PlatformRepository)
		client := new(testutil.RAWGClient)

		defer repo.AssertExpectations(t)
		defer client.AssertExpectations(t)

		svc := service.NewPlatformService(repo, client)
		catalog := &rawg.ParentPlatformsResponse{Results: []rawg.ParentPlatform{
			{Name: "Xbox", Platforms: []rawg.Platform{{ID: 15, Name: "Xbox Series", Slug: "series"}}},
			{Name: "PC", Platforms: []rawg.Platform{{ID: 4, Name: "PC"}}},
		}}

		client.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		repo.On("GetImportedRAWGIDs", ctx).Return([]int{15}, nil).Once()
		req := dto.ExplorePlatformRequest{Search: " SERIES ", Category: " xbox ", Page: 1, Limit: 1}
		items, meta, err := svc.ExplorePlatforms(ctx, req)

		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.True(t, items[0].IsImported)
		assert.EqualValues(t, 1, meta.TotalItems)

		client.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		repo.On("GetImportedRAWGIDs", ctx).Return([]int{15}, nil).Once()

		req.Page = 2
		items, _, err = svc.ExplorePlatforms(ctx, req)

		require.NoError(t, err)
		assert.NotNil(t, items)
		assert.Empty(t, items)

		req.Category = "PC"
		_, _, err = svc.ExplorePlatforms(ctx, req)

		require.ErrorIs(t, err, domain.ErrInvalidCategory)
	})

	t.Run("import", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.PlatformRepository)
		client := new(testutil.RAWGClient)

		defer repo.AssertExpectations(t)
		defer client.AssertExpectations(t)

		svc := service.NewPlatformService(repo, client)
		catalog := &rawg.ParentPlatformsResponse{Results: []rawg.ParentPlatform{
			{Name: "Xbox", Platforms: []rawg.Platform{{ID: 15, Name: "Xbox Series", Slug: "series"}}},
			{Name: "PC", Platforms: []rawg.Platform{{ID: 4, Name: "PC"}}},
		}}

		for _, id := range []int{15, 4, 99} {
			repo.On("FindByRAWGID", ctx, id).Return(nil, domain.ErrPlatformNotFound).Once()
		}

		client.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		want := &domain.Platform{RawgPlatformID: 15, Name: "Xbox Series", Slug: "series", Category: "Xbox"}

		repo.On("Create", ctx, want).Return(nil).Once()
		platform, err := svc.ImportPlatform(ctx, 15)
		require.NoError(t, err)
		assert.Equal(t, want, platform)

		client.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		_, err = svc.ImportPlatform(ctx, 4)
		require.ErrorIs(t, err, domain.ErrUnsupportedPlatform)

		client.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		_, err = svc.ImportPlatform(ctx, 99)
		require.ErrorIs(t, err, domain.ErrRAWGPlatformNotFound)
	})

	t.Run("upstream_error", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.PlatformRepository)
		client := new(testutil.RAWGClient)

		defer repo.AssertExpectations(t)
		defer client.AssertExpectations(t)

		svc := service.NewPlatformService(repo, client)

		client.On("GetParentPlatforms", ctx).Return(nil, errors.New("upstream failure")).Once()
		_, _, err := svc.ExplorePlatforms(ctx, dto.ExplorePlatformRequest{Page: 1, Limit: 10})
		require.ErrorIs(t, err, domain.ErrRAWGAPI)
	})
}

func TestConsoleService(t *testing.T) {
	t.Run("rejects_blank_serial", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.ConsoleRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewConsoleService(repo, platforms)

		_, err := svc.CreateConsole(
			ctx,
			1,
			"  ",
			1,
		)

		require.ErrorIs(t, err, domain.ErrInvalidConsoleInput)
	})

	t.Run("creates_console_with_normalized_serial", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.ConsoleRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewConsoleService(repo, platforms)

		platform := domain.Platform{ID: 1, Name: "Xbox"}
		want := &domain.Console{
			PlatformID:      1,
			SerialNumber:    "SERIAL",
			SecurityDeposit: 1,
			Availability:    true,
		}
		platforms.On("FindByID", ctx, int64(1)).Return(&domain.PlatformWithStock{Platform: platform}, nil).Once()
		repo.On("FindBySerialNumber", ctx, "SERIAL").Return(nil, domain.ErrConsoleNotFound).Once()
		repo.On("Create", ctx, want).Return(nil).Once()

		console, err := svc.CreateConsole(
			ctx,
			1,
			" serial ",
			1,
		)

		require.NoError(t, err)
		assert.Equal(t, platform, console.Platform)
	})

	t.Run("rejects_duplicate_serial", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.ConsoleRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewConsoleService(repo, platforms)

		platform := &domain.PlatformWithStock{Platform: domain.Platform{ID: 1, Name: "Xbox"}}
		existing := &domain.Console{PlatformID: 1, SerialNumber: "SERIAL"}
		platforms.On("FindByID", ctx, int64(1)).Return(platform, nil).Once()
		repo.On("FindBySerialNumber", ctx, "SERIAL").Return(existing, nil).Once()

		_, err := svc.CreateConsole(
			ctx,
			1,
			"serial",
			1,
		)

		require.ErrorIs(t, err, domain.ErrSerialNumberAlreadyExists)
	})

	t.Run("rejects_update_while_rented", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.ConsoleRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewConsoleService(repo, platforms)

		repo.On(
			"Update",
			ctx,
			int64(1),
			"SERIAL",
			int64(2),
		).Return(nil, domain.ErrConsoleCurrentlyRented).Once()

		_, err := svc.UpdateConsole(
			ctx,
			1,
			"serial",
			2,
		)

		require.ErrorIs(t, err, domain.ErrConsoleCurrentlyRented)
	})
}

func TestRentalPlanService(t *testing.T) {
	t.Run("rejects_invalid_duration", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalPlanRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewRentalPlanService(repo, platforms)

		for _, days := range []int{0, 8, 366} {
			_, err := svc.CreateRentalPlan(
				ctx,
				1,
				days,
				1,
			)

			require.ErrorIs(t, err, domain.ErrInvalidRentalPlanInput)
		}

	})

	t.Run("rejects_zero_price", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalPlanRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewRentalPlanService(repo, platforms)

		_, err := svc.CreateRentalPlan(
			ctx,
			1,
			7,
			0,
		)

		require.ErrorIs(t, err, domain.ErrInvalidRentalPlanInput)
	})

	for _, plan := range []struct {
		days int
		name string
	}{
		{days: 7, name: domain.PlanWeekly},
		{days: 30, name: domain.PlanMonthly},
		{days: 365, name: domain.PlanYearly},
	} {
		t.Run("creates_"+plan.name, func(t *testing.T) {
			ctx := context.Background()
			repo := new(testutil.RentalPlanRepository)
			platforms := new(testutil.PlatformRepository)

			defer repo.AssertExpectations(t)
			defer platforms.AssertExpectations(t)

			svc := service.NewRentalPlanService(repo, platforms)

			want := &domain.RentalPlan{
				Name:         plan.name,
				DurationDays: plan.days,
				PlatformID:   1,
				Price:        1,
				IsActive:     true,
			}
			platforms.On("FindByID", ctx, int64(1)).Return(&domain.PlatformWithStock{}, nil).Once()

			repo.On(
				"FindByPlatformAndDuration",
				ctx,
				int64(1),
				plan.days,
			).Return(nil, domain.ErrRentalPlanNotFound).Once()

			repo.On("Create", ctx, want).Return(nil).Once()

			created, err := svc.CreateRentalPlan(
				ctx,
				1,
				plan.days,
				1,
			)

			require.NoError(t, err)
			assert.Equal(t, want, created)
		})
	}

	t.Run("rejects_duplicate_plan", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalPlanRepository)
		platforms := new(testutil.PlatformRepository)

		defer repo.AssertExpectations(t)
		defer platforms.AssertExpectations(t)

		svc := service.NewRentalPlanService(repo, platforms)

		platforms.On("FindByID", ctx, int64(1)).Return(&domain.PlatformWithStock{}, nil).Once()

		repo.On(
			"FindByPlatformAndDuration",
			ctx,
			int64(1),
			7,
		).Return(&domain.RentalPlan{}, nil).Once()

		_, err := svc.CreateRentalPlan(
			ctx,
			1,
			7,
			1,
		)

		require.ErrorIs(t, err, domain.ErrRentalPlanAlreadyExists)
	})
}

func TestTopupService(t *testing.T) {
	t.Run("rejects_amount_outside_limits", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.TopupRepository)
		users := new(testutil.UserRepository)

		defer repo.AssertExpectations(t)
		defer users.AssertExpectations(t)

		svc := service.NewTopupService(repo, users)

		for _, amount := range []int64{9999, 1000001} {
			_, err := svc.CreateTopup(
				ctx,
				7,
				amount,
				"Sender",
				"Bank",
				"Reference",
			)

			require.ErrorIs(t, err, domain.ErrInvalidTopupInput)
		}

	})

	t.Run("accepts_amount_at_limits", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.TopupRepository)
		users := new(testutil.UserRepository)

		defer repo.AssertExpectations(t)
		defer users.AssertExpectations(t)

		svc := service.NewTopupService(repo, users)

		for _, amount := range []int64{10000, 1000000} {
			want := &domain.Topup{
				UserID:            7,
				Amount:            amount,
				SenderName:        "Sender",
				BankName:          "BANK",
				TransferReference: "REF",
				Status:            domain.TopupStatusPending,
			}
			users.On("FindByID", ctx, int64(7)).Return(&domain.User{ID: 7}, nil).Once()
			repo.On("Create", ctx, want).Return(nil).Once()

			topup, err := svc.CreateTopup(
				ctx,
				7,
				amount,
				" Sender ",
				" bank ",
				" ref ",
			)

			require.NoError(t, err)
			assert.Equal(t, want, topup)
		}

	})

	t.Run("checks_customer_ownership", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.TopupRepository)
		users := new(testutil.UserRepository)

		defer repo.AssertExpectations(t)
		defer users.AssertExpectations(t)

		svc := service.NewTopupService(repo, users)

		repo.On(
			"FindByIDAndUserID",
			ctx,
			int64(51),
			int64(7),
		).Return(nil, domain.ErrTopupNotFound).Once()

		_, err := svc.GetCustomerTopupDetail(ctx, 7, 51)

		require.ErrorIs(t, err, domain.ErrTopupNotFound)
	})

	t.Run("rejects_duplicate_credit", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.TopupRepository)
		users := new(testutil.UserRepository)

		defer repo.AssertExpectations(t)
		defer users.AssertExpectations(t)

		svc := service.NewTopupService(repo, users)

		repo.On(
			"Approve",
			ctx,
			int64(51),
			int64(2),
		).Return(nil, domain.ErrTransferAlreadyCredited).Once()

		_, err := svc.ApproveTopup(ctx, 51, 2)

		require.ErrorIs(t, err, domain.ErrTransferAlreadyCredited)
	})

	t.Run("rejects_blank_rejection_reason", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.TopupRepository)
		users := new(testutil.UserRepository)

		defer repo.AssertExpectations(t)
		defer users.AssertExpectations(t)

		svc := service.NewTopupService(repo, users)

		_, err := svc.RejectTopup(
			ctx,
			51,
			2,
			"  ",
		)

		require.ErrorIs(t, err, domain.ErrInvalidTopupInput)
	})
}

func TestRentalService(t *testing.T) {
	t.Run("rejects_invalid_console_id", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalRepository)

		defer repo.AssertExpectations(t)

		svc := service.NewRentalService(repo)

		_, err := svc.CreateRental(
			ctx,
			7,
			0,
			5,
		)

		require.ErrorIs(t, err, domain.ErrInvalidRentalInput)
	})

	t.Run("returns_repository_errors", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalRepository)
		defer repo.AssertExpectations(t)

		svc := service.NewRentalService(repo)

		// Error aturan rental dari repository harus sampai ke handler.
		failures := []error{
			domain.ErrOverdueRentalExists,
			domain.ErrRentalPlanInactive,
			domain.ErrRentalPlanMismatch,
			domain.ErrConsoleNotAvailable,
			domain.ErrInsufficientBalance,
			errors.New("db failure"),
		}

		for _, failure := range failures {
			repo.On(
				"Create",
				ctx,
				int64(7),
				int64(3),
				int64(5),
			).Return(nil, failure).Once()

			_, err := svc.CreateRental(
				ctx,
				7,
				3,
				5,
			)

			require.ErrorIs(t, err, failure)
		}

	})

	t.Run("creates_rental", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalRepository)

		defer repo.AssertExpectations(t)

		svc := service.NewRentalService(repo)

		want := &domain.CreateRentalResult{
			Rental:           domain.Rental{ID: 51, UserID: 7, ConsoleID: 3, RentalPlanID: 5},
			RemainingBalance: 1000,
		}

		repo.On(
			"Create",
			ctx,
			int64(7),
			int64(3),
			int64(5),
		).Return(want, nil).Once()

		rented, err := svc.CreateRental(
			ctx,
			7,
			3,
			5,
		)

		require.NoError(t, err)
		assert.Equal(t, want, rented)
	})

	t.Run("lists_customer_rentals_with_pagination", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalRepository)

		defer repo.AssertExpectations(t)

		svc := service.NewRentalService(repo)

		now := time.Unix(100, 0)
		filter := domain.CustomerRentalFilter{
			UserID:     7,
			Status:     "rented",
			PlatformID: 3,
			Limit:      10,
			Offset:     10,
			Order:      "desc",
			Now:        now,
		}
		request := dto.ListCustomerRentalRequest{
			Status:     " RENTED ",
			PlatformID: 3,
			Page:       2,
			Limit:      10,
			Order:      "desc",
		}
		repo.On("FindAllByUserID", ctx, filter).Return([]domain.Rental{}, int64(11), nil).Once()

		items, meta, err := svc.GetCustomerRentals(
			ctx,
			7,
			request,
			now,
		)

		require.NoError(t, err)
		assert.Empty(t, items)
		assert.Equal(t, 2, meta.TotalPages)
	})

	t.Run("rejects_second_return", func(t *testing.T) {
		ctx := context.Background()
		repo := new(testutil.RentalRepository)

		defer repo.AssertExpectations(t)

		svc := service.NewRentalService(repo)

		repo.On(
			"Return",
			ctx,
			int64(51),
			int64(2),
		).Return(nil, domain.ErrRentalAlreadyReturned).Once()

		_, err := svc.ReturnRental(ctx, 51, 2)

		require.ErrorIs(t, err, domain.ErrRentalAlreadyReturned)
	})
}
