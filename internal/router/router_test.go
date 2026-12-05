package router_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"game-console-rental/internal/auth"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/external/rawg"
	"game-console-rental/internal/handler"
	"game-console-rental/internal/middleware"
	"game-console-rental/internal/router"
	"game-console-rental/internal/service"
	"game-console-rental/internal/testutil"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type routerFixture struct {
	engine        *gin.Engine
	jwt           *auth.JWTManager
	adminToken    string
	customerToken string
	users         *testutil.UserRepository
	platforms     *testutil.PlatformRepository
	consoles      *testutil.ConsoleRepository
	plans         *testutil.RentalPlanRepository
	topups        *testutil.TopupRepository
	rentals       *testutil.RentalRepository
	catalog       *testutil.RAWGClient
}

// Setiap subtest membuat router dan mock sendiri agar ekspektasi tidak terbawa ke tes lain.
func newRouterFixture(t *testing.T) *routerFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)

	f := &routerFixture{
		jwt:       auth.NewJWTManager("router-test-key", 1),
		users:     new(testutil.UserRepository),
		platforms: new(testutil.PlatformRepository),
		consoles:  new(testutil.ConsoleRepository),
		plans:     new(testutil.RentalPlanRepository),
		topups:    new(testutil.TopupRepository),
		rentals:   new(testutil.RentalRepository),
		catalog:   new(testutil.RAWGClient),
	}

	f.engine = router.NewRouter(
		handler.NewAuthHandler(service.NewAuthService(f.users, f.jwt)),
		handler.NewUserHandler(service.NewUserService(f.users)),
		handler.NewPlatformHandler(service.NewPlatformService(f.platforms, f.catalog)),
		handler.NewConsoleHandler(service.NewConsoleService(f.consoles, f.platforms)),
		handler.NewRentalPlanHandler(service.NewRentalPlanService(f.plans, f.platforms)),
		handler.NewTopupHandler(service.NewTopupService(f.topups, f.users)),
		handler.NewRentalHandler(service.NewRentalService(f.rentals)),
		middleware.Authenticate(f.jwt),
		middleware.RequireRole(domain.RoleAdmin),
		middleware.RequireRole(domain.RoleCustomer),
	)

	var err error
	f.adminToken, err = f.jwt.GenerateToken(2, domain.RoleAdmin)
	require.NoError(t, err)
	f.customerToken, err = f.jwt.GenerateToken(7, domain.RoleCustomer)
	require.NoError(t, err)

	return f
}

func TestBusinessRoutes(t *testing.T) {
	t.Run("Healthy", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodGet,
			"/health",
			"",
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.JSONEq(t, `{"status":"healthy"}`, string(payload.Data))
		assert.Nil(t, payload.Meta)
	})

	t.Run("Register", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		ctx := context.Background()

		f.users.On("FindByEmail", ctx, "new@example.test").Return(nil, domain.ErrUserNotFound).Once()
		f.users.On("Create", ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Role == domain.RoleCustomer && u.Email == "new@example.test"
		})).Return(nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/auth/register",
			"",
			`{"name":"Sample Customer","email":"new@example.test","password":"fixture-password","role":"admin"}`,
		)

		payload := assertSuccess(t, rec, http.StatusCreated)
		assert.Contains(t, string(payload.Data), `"role":"customer"`)
	})

	t.Run("Login", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		ctx := context.Background()
		hash, err := auth.HashPassword("fixture-password")
		require.NoError(t, err)
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: hash}

		f.users.On("FindByEmail", ctx, "customer@example.test").Return(customer, nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/auth/login",
			"",
			`{"email":"customer@example.test","password":"fixture-password"}`,
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		var login struct {
			AccessToken string `json:"access_token"`
		}
		require.NoError(t, json.Unmarshal(payload.Data, &login))

		claims, err := f.jwt.VerifyToken(login.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, "7", claims.Subject)
	})

	t.Run("GetProfile", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}

		f.users.On("FindByID", ctx, int64(7)).Return(customer, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/users/me",
			f.customerToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"email":"customer@example.test"`)
	})

	t.Run("GetPlatforms", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		ctx := context.Background()

		f.platforms.On("FindAll", ctx, domain.PlatformFilter{Search: "Box", Limit: 2, Offset: 2, Sort: "name", Order: "asc"}).Return([]domain.PlatformWithStock{}, int64(3), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/platforms?page=2&limit=2&search=Box&sort=name&order=asc",
			"",
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 3, 2)
	})

	t.Run("GetPlatformDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		ctx := context.Background()
		stock := &domain.PlatformWithStock{Platform: domain.Platform{ID: 3, Category: "Xbox"}}

		f.platforms.On("FindByID", ctx, int64(3)).Return(stock, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/platforms/3",
			"",
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"category":"Xbox"`)
	})

	t.Run("ExplorePlatforms", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		defer f.catalog.AssertExpectations(t)
		ctx := context.Background()

		f.catalog.On("GetParentPlatforms", ctx).Return(&rawg.ParentPlatformsResponse{}, nil).Once()
		f.platforms.On("GetImportedRAWGIDs", ctx).Return([]int{}, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/rawg/platforms?page=2&limit=2&category=Xbox",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("ImportPlatform", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		defer f.catalog.AssertExpectations(t)
		ctx := context.Background()

		f.platforms.On("FindByRAWGID", ctx, 15).Return(nil, domain.ErrPlatformNotFound).Once()
		catalog := &rawg.ParentPlatformsResponse{
			Results: []rawg.ParentPlatform{
				{Name: "Xbox", Platforms: []rawg.Platform{{ID: 15, Name: "Xbox", Slug: "xbox"}}},
			},
		}
		f.catalog.On("GetParentPlatforms", ctx).Return(catalog, nil).Once()
		f.platforms.On("Create", ctx, &domain.Platform{RawgPlatformID: 15, Name: "Xbox", Slug: "xbox", Category: "Xbox"}).Return(nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/admin/platforms/import",
			f.adminToken,
			`{"rawg_platform_id":15}`,
		)

		assertSuccess(t, rec, http.StatusCreated)
	})

	t.Run("GetConsoles", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.consoles.AssertExpectations(t)
		ctx := context.Background()

		available := true
		filter := domain.ConsoleFilter{
			Availability: &available,
			PlatformID:   3,
			Offset:       2,
			Limit:        2,
			Sort:         "security_deposit",
			Order:        "desc",
		}
		f.consoles.On("FindAll", ctx, filter).Return([]domain.Console{}, int64(0), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/consoles?page=2&limit=2&availability=true&platform_id=3&sort=security_deposit",
			"",
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("GetConsoleDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.consoles.AssertExpectations(t)
		ctx := context.Background()

		console := &domain.Console{ID: 3, PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}
		f.consoles.On("FindByID", ctx, int64(3)).Return(&domain.ConsoleWithPlans{Console: *console}, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/consoles/3",
			"",
			"",
		)

		assertSuccess(t, rec, http.StatusOK)
		assert.NotContains(t, rec.Body.String(), `"serial_number"`)
	})

	t.Run("CreateConsole", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		defer f.consoles.AssertExpectations(t)
		ctx := context.Background()
		stock := &domain.PlatformWithStock{Platform: domain.Platform{ID: 3, Category: "Xbox"}}

		f.platforms.On("FindByID", ctx, int64(3)).Return(stock, nil).Once()
		f.consoles.On("FindBySerialNumber", ctx, "SECRET-SERIAL").Return(nil, domain.ErrConsoleNotFound).Once()
		f.consoles.On("Create", ctx, &domain.Console{PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}).Return(nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/admin/consoles",
			f.adminToken,
			`{"platform_id":3,"serial_number":" secret-serial ","security_deposit":20000}`,
		)

		payload := assertSuccess(t, rec, http.StatusCreated)
		assert.Contains(t, string(payload.Data), `"serial_number":"SECRET-SERIAL"`)
	})

	t.Run("UpdateConsole", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.consoles.AssertExpectations(t)
		ctx := context.Background()
		console := &domain.Console{ID: 3, PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}

		f.consoles.On("Update", ctx, int64(3), "SECRET-SERIAL", int64(20000)).Return(console, nil).Once()

		rec := request(
			f.engine,
			http.MethodPut,
			"/api/v1/admin/consoles/3",
			f.adminToken,
			`{"serial_number":"secret-serial","security_deposit":20000}`,
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"serial_number":"SECRET-SERIAL"`)
	})

	t.Run("GetActiveRentalPlans", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		defer f.plans.AssertExpectations(t)
		ctx := context.Background()
		stock := &domain.PlatformWithStock{Platform: domain.Platform{ID: 3, Category: "Xbox"}}

		f.platforms.On("FindByID", ctx, int64(3)).Return(stock, nil).Once()
		f.plans.On("FindActiveByPlatformID", ctx, int64(3)).Return([]domain.RentalPlan{}, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/platforms/3/plans",
			"",
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.JSONEq(t, `[]`, string(payload.Data))
	})

	t.Run("CreateRentalPlan", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.platforms.AssertExpectations(t)
		defer f.plans.AssertExpectations(t)
		ctx := context.Background()
		stock := &domain.PlatformWithStock{Platform: domain.Platform{ID: 3, Category: "Xbox"}}

		f.platforms.On("FindByID", ctx, int64(3)).Return(stock, nil).Once()
		f.plans.On("FindByPlatformAndDuration", ctx, int64(3), 7).Return(nil, domain.ErrRentalPlanNotFound).Once()
		plan := &domain.RentalPlan{
			Name: domain.PlanWeekly, DurationDays: 7, PlatformID: 3, Price: 10000, IsActive: true,
		}
		f.plans.On("Create", ctx, plan).Return(nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/admin/rental-plans",
			f.adminToken,
			`{"platform_id":3,"duration_days":7,"price":10000}`,
		)

		assertSuccess(t, rec, http.StatusCreated)
	})

	t.Run("UpdateRentalPlanPrice", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.plans.AssertExpectations(t)
		ctx := context.Background()
		plan := &domain.RentalPlan{ID: 3, PlatformID: 3, DurationDays: 7, Price: 10000}

		f.plans.On("UpdatePrice", ctx, int64(3), int64(10000)).Return(plan, nil).Once()

		rec := request(
			f.engine,
			http.MethodPut,
			"/api/v1/admin/rental-plans/3",
			f.adminToken,
			`{"price":10000}`,
		)

		assertSuccess(t, rec, http.StatusOK)
	})

	t.Run("UpdateRentalPlanStatus", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.plans.AssertExpectations(t)
		ctx := context.Background()
		plan := &domain.RentalPlan{ID: 3, PlatformID: 3, DurationDays: 7, Price: 10000}

		f.plans.On("UpdateStatus", ctx, int64(3), false).Return(plan, nil).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/rental-plans/3/status",
			f.adminToken,
			`{"is_active":false}`,
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"is_active":false`)
	})

	t.Run("CreateTopup", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}

		f.users.On("FindByID", ctx, int64(7)).Return(customer, nil).Once()
		f.topups.On("Create", ctx, &domain.Topup{UserID: 7, Amount: 10000, SenderName: "Customer", BankName: "BANK", TransferReference: "REF", Status: "pending"}).Return(nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/topups",
			f.customerToken,
			`{"amount":10000,"sender_name":"Customer","bank_name":"bank","transfer_reference":"ref"}`,
		)

		assertSuccess(t, rec, http.StatusCreated)
	})

	t.Run("GetCustomerTopups", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()

		f.topups.On("FindAllByUserID", ctx, domain.CustomerTopupFilter{UserID: 7, Status: "pending", Limit: 2, Offset: 2, Order: "desc"}).Return([]domain.Topup{}, int64(0), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/topups?page=2&limit=2&status=pending",
			f.customerToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("GetCustomerTopupDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}
		topup := &domain.Topup{ID: 3, UserID: 7, Amount: 10000, Status: "pending", User: *customer}

		f.topups.On("FindByIDAndUserID", ctx, int64(3), int64(7)).Return(topup, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/topups/3",
			f.customerToken,
			"",
		)

		assertSuccess(t, rec, http.StatusOK)
	})

	t.Run("GetAdminTopups", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()

		f.topups.On("FindAll", ctx, domain.AdminTopupFilter{Search: "REF", Limit: 2, Offset: 2, Order: "desc"}).Return([]domain.Topup{}, int64(0), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/topups?page=2&limit=2&search=REF",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("GetAdminTopupDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}
		topup := &domain.Topup{ID: 3, UserID: 7, Amount: 10000, Status: "pending", User: *customer}

		f.topups.On("FindByID", ctx, int64(3)).Return(topup, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/topups/3",
			f.adminToken,
			"",
		)

		assertSuccess(t, rec, http.StatusOK)
	})

	t.Run("ApproveTopup", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()

		f.topups.On("Approve", ctx, int64(3), int64(2)).Return(&domain.Topup{ID: 3, Status: "approved"}, nil).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/topups/3/approve",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"status":"approved"`)
	})

	t.Run("RejectTopup", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		ctx := context.Background()

		f.topups.On("Reject", ctx, int64(3), int64(2), "Transfer mismatch").Return(&domain.Topup{ID: 3, Status: "rejected"}, nil).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/topups/3/reject",
			f.adminToken,
			`{"rejection_reason":" Transfer mismatch "}`,
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"status":"rejected"`)
	})

	t.Run("CreateRental", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}
		console := &domain.Console{ID: 3, PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}
		rental := &domain.Rental{ID: 3, UserID: 7, Status: "rented", Console: *console, User: *customer, DueDate: time.Now().Add(time.Hour)}

		f.rentals.On("Create", ctx, int64(7), int64(3), int64(5)).Return(&domain.CreateRentalResult{Rental: *rental, RemainingBalance: 1000}, nil).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/rentals",
			f.customerToken,
			`{"console_id":3,"rental_plan_id":5}`,
		)

		payload := assertSuccess(t, rec, http.StatusCreated)
		assert.Contains(t, string(payload.Data), `"remaining_balance":1000`)
		assert.NotContains(t, string(payload.Data), `"serial_number"`)
	})

	t.Run("GetCustomerRentals", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()

		f.rentals.On("FindAllByUserID", ctx, mock.MatchedBy(func(f domain.CustomerRentalFilter) bool {
			return f.UserID == 7 && f.Status == "rented" && f.Limit == 2 && f.Offset == 2 && !f.Now.IsZero()
		})).Return([]domain.Rental{}, int64(0), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/rentals?page=2&limit=2&status=rented",
			f.customerToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("GetCustomerRentalDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}
		console := &domain.Console{ID: 3, PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}
		rental := &domain.Rental{ID: 3, UserID: 7, Status: "rented", Console: *console, User: *customer, DueDate: time.Now().Add(time.Hour)}

		f.rentals.On("FindByIDAndUserID", ctx, int64(3), int64(7)).Return(rental, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/rentals/3",
			f.customerToken,
			"",
		)

		assertSuccess(t, rec, http.StatusOK)
		assert.NotContains(t, rec.Body.String(), `"serial_number"`)
	})

	t.Run("GetAdminRentals", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()

		f.rentals.On("FindAll", ctx, mock.MatchedBy(func(f domain.AdminRentalFilter) bool {
			return f.Search == "Xbox" && f.Status == "overdue" && f.Limit == 2 && f.Offset == 2 && !f.Now.IsZero()
		})).Return([]domain.Rental{}, int64(0), nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/rentals?page=2&limit=2&search=Xbox&status=overdue",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assertPage(t, payload, 0, 0)
	})

	t.Run("GetAdminRentalDetail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()
		customer := &domain.User{ID: 7, Email: "customer@example.test", Name: "Customer", Role: domain.RoleCustomer, Password: "fixture-hash"}
		console := &domain.Console{ID: 3, PlatformID: 3, SerialNumber: "SECRET-SERIAL", SecurityDeposit: 20000, Availability: true}
		rental := &domain.Rental{ID: 3, UserID: 7, Status: "rented", Console: *console, User: *customer, DueDate: time.Now().Add(time.Hour)}

		f.rentals.On("FindByID", ctx, int64(3)).Return(rental, nil).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/rentals/3",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"serial_number":"SECRET-SERIAL"`)
	})

	t.Run("ReturnRental", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		ctx := context.Background()

		f.rentals.On("Return", ctx, int64(3), int64(2)).Return(&domain.ReturnRentalResult{Rental: domain.Rental{ID: 3, Status: "returned"}, RefundedAmount: 20000, Availability: true}, nil).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/rentals/3/return",
			f.adminToken,
			"",
		)

		payload := assertSuccess(t, rec, http.StatusOK)
		assert.Contains(t, string(payload.Data), `"refunded_amount":20000`)
	})
}

// Pilih satu contoh untuk setiap jenis validasi dan uji konflik bisnis yang penting.
func TestBusinessRouteErrors(t *testing.T) {
	t.Run("ProfileRequiresToken", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/users/me",
			"",
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusUnauthorized,
			"UNAUTHORIZED",
		)
	})

	t.Run("CustomerCannotApproveTopup", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/topups/3/approve",
			f.customerToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusForbidden,
			"FORBIDDEN",
		)
	})

	t.Run("AdminCannotCreateRental", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/rentals",
			f.adminToken,
			`{"console_id":3,"rental_plan_id":5}`,
		)

		assertFailure(
			t,
			rec,
			http.StatusForbidden,
			"FORBIDDEN",
		)
	})

	t.Run("RegisterRejectsMalformedJSON", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/auth/register",
			"",
			`{`,
		)

		assertFailure(
			t,
			rec,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
		)
	})

	t.Run("PlatformsRejectInvalidPageSize", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/platforms?limit=101",
			"",
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
		)
	})

	t.Run("ConsoleRejectsInvalidID", func(t *testing.T) {
		f := newRouterFixture(t)

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/consoles/0",
			"",
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
		)
	})

	t.Run("CustomerCannotReadAnotherTopup", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		f.topups.On("FindByIDAndUserID", context.Background(), int64(99), int64(7)).Return(nil, domain.ErrTopupNotFound).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/topups/99",
			f.customerToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusNotFound,
			"TOPUP_NOT_FOUND",
		)
	})

	t.Run("CustomerCannotReadAnotherRental", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		f.rentals.On("FindByIDAndUserID", context.Background(), int64(99), int64(7)).Return(nil, domain.ErrRentalNotFound).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/rentals/99",
			f.customerToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusNotFound,
			"RENTAL_NOT_FOUND",
		)
	})

	t.Run("ApproveTopupRejectsDuplicateTransfer", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.topups.AssertExpectations(t)
		f.topups.On("Approve", context.Background(), int64(3), int64(2)).Return(nil, domain.ErrTransferAlreadyCredited).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/topups/3/approve",
			f.adminToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusConflict,
			"TRANSFER_ALREADY_CREDITED",
		)
	})

	t.Run("ReturnRentalRejectsSecondReturn", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		f.rentals.On("Return", context.Background(), int64(3), int64(2)).Return(nil, domain.ErrRentalAlreadyReturned).Once()

		rec := request(
			f.engine,
			http.MethodPatch,
			"/api/v1/admin/rentals/3/return",
			f.adminToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusConflict,
			"RENTAL_ALREADY_RETURNED",
		)
	})

	t.Run("CreateRentalRejectsInsufficientBalance", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		f.rentals.On("Create", context.Background(), int64(7), int64(3), int64(5)).Return(nil, &domain.InsufficientBalanceError{AvailableBalance: 2, RequiredBalance: 30000}).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/rentals",
			f.customerToken,
			`{"console_id":3,"rental_plan_id":5}`,
		)

		assertFailure(
			t,
			rec,
			http.StatusConflict,
			"INSUFFICIENT_BALANCE",
		)
		assert.Contains(t, rec.Body.String(), `"required_balance":30000`)
	})

	t.Run("ProfileHandlesRepositoryError", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		f.users.On("FindByID", context.Background(), int64(7)).Return(nil, context.DeadlineExceeded).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/users/me",
			f.customerToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusInternalServerError,
			"INTERNAL_SERVER_ERROR",
		)
	})

	t.Run("LoginRejectsUnknownEmail", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.users.AssertExpectations(t)
		f.users.On("FindByEmail", context.Background(), "unknown@example.test").Return(nil, domain.ErrUserNotFound).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/auth/login",
			"",
			`{"email":"unknown@example.test","password":"fixture-password"}`,
		)

		assertFailure(
			t,
			rec,
			http.StatusUnauthorized,
			"INVALID_CREDENTIALS",
		)
	})

	t.Run("UpdateConsoleRejectsActiveRental", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.consoles.AssertExpectations(t)
		f.consoles.On("Update", context.Background(), int64(3), "SECRET-SERIAL", int64(20000)).Return(nil, domain.ErrConsoleCurrentlyRented).Once()

		rec := request(
			f.engine,
			http.MethodPut,
			"/api/v1/admin/consoles/3",
			f.adminToken,
			`{"serial_number":"secret-serial","security_deposit":20000}`,
		)

		assertFailure(
			t,
			rec,
			http.StatusConflict,
			"CONSOLE_CURRENTLY_RENTED",
		)
	})

	t.Run("ExplorePlatformsHandlesRAWGFailure", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.catalog.AssertExpectations(t)
		f.catalog.On("GetParentPlatforms", context.Background()).Return(nil, context.DeadlineExceeded).Once()

		rec := request(
			f.engine,
			http.MethodGet,
			"/api/v1/admin/rawg/platforms",
			f.adminToken,
			"",
		)

		assertFailure(
			t,
			rec,
			http.StatusBadGateway,
			"RAWG_API_ERROR",
		)
	})

	t.Run("CreateRentalRejectsOverdueCustomer", func(t *testing.T) {
		f := newRouterFixture(t)
		defer f.rentals.AssertExpectations(t)
		f.rentals.On("Create", context.Background(), int64(7), int64(3), int64(5)).Return(nil, domain.ErrOverdueRentalExists).Once()

		rec := request(
			f.engine,
			http.MethodPost,
			"/api/v1/rentals",
			f.customerToken,
			`{"console_id":3,"rental_plan_id":5}`,
		)

		assertFailure(
			t,
			rec,
			http.StatusConflict,
			"OVERDUE_RENTAL_EXISTS",
		)
	})
}

func request(
	engine http.Handler,
	method string,
	path string,
	token string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type routeResponse struct {
	Success bool
	Message string
	Data    json.RawMessage
	Error   json.RawMessage
	Meta    *struct {
		Page       int
		Limit      int
		TotalItems int64 `json:"total_items"`
		TotalPages int   `json:"total_pages"`
	}
}

func assertSuccess(t *testing.T, rec *httptest.ResponseRecorder, status int) routeResponse {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())

	var payload routeResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	assert.True(t, payload.Success)
	assert.NotEmpty(t, payload.Message)
	assert.Equal(t, "null", string(payload.Error))
	assert.NotEmpty(t, payload.Data)
	assert.NotEqual(t, "null", string(payload.Data))
	assert.NotContains(t, rec.Body.String(), `"password"`)
	assert.NotContains(t, rec.Body.String(), "fixture-hash")
	return payload
}

func assertPage(t *testing.T, payload routeResponse, totalItems int64, totalPages int) {
	t.Helper()
	require.NotNil(t, payload.Meta)

	assert.Equal(t, 2, payload.Meta.Page)
	assert.Equal(t, 2, payload.Meta.Limit)
	assert.Equal(t, totalItems, payload.Meta.TotalItems)
	assert.Equal(t, totalPages, payload.Meta.TotalPages)
	assert.JSONEq(t, `[]`, string(payload.Data))
}

func assertFailure(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	status int,
	code string,
) {
	t.Helper()
	require.Equal(t, status, rec.Code, rec.Body.String())

	var payload struct {
		Success bool
		Data    json.RawMessage
		Error   *struct{ Code string }
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.NotNil(t, payload.Error)
	assert.Equal(t, code, payload.Error.Code)
	assert.False(t, payload.Success)
	assert.Equal(t, "null", string(payload.Data))
}
