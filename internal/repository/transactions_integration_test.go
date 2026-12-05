package repository_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"game-console-rental/internal/config"
	"game-console-rental/internal/domain"
	"game-console-rental/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	initialBalance int64 = 100000
	rentalCost     int64 = 10000
	deposit        int64 = 20000
	topupAmount    int64 = 10000
)

type transactionFixture struct {
	t                      *testing.T
	db                     *gorm.DB
	ctx                    context.Context
	topups                 *repository.TopupRepository
	rentals                *repository.RentalRepository
	customer, other, admin domain.User
	platform               domain.Platform
	plan                   domain.RentalPlan
	console                domain.Console
}

func TestPostgresTransactions(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to a dedicated PostgreSQL database ending in _test")
	}
	target, err := url.Parse(dsn)
	require.NoError(t, err)

	require.True(
		t,
		target.Scheme == "postgres" || target.Scheme == "postgresql",
		"expected a PostgreSQL URL",
	)

	require.True(
		t,
		strings.HasSuffix(target.Path, "_test"),
		"expected a dedicated database name ending in _test",
	)

	require.NotContains(t, target.Query(), "dbname")
	require.NotContains(t, target.Query(), "database")
	require.NotContains(t, target.Query(), "service")

	// Tiap skenario memakai schema tersendiri agar data dan constraint tidak bercampur.
	t.Run("ConcurrentApprovalSameID", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		topup := f.newTopup(f.customer.ID, "ref")

		outcomes := raceTwo(
			func() error { return f.approve(topup.ID) },
			func() error { return f.approve(topup.ID) },
		)

		expectOneSuccess(t, outcomes, domain.ErrTopupAlreadyProcessed)
		f.checkTopup(topup.ID, domain.TopupStatusApproved)
		f.checkBalance(f.customer.ID, initialBalance+topupAmount)
	})

	t.Run("ConcurrentApprovalDuplicateTransfer", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		first := f.newTopup(f.customer.ID, "same")
		second := f.newTopup(f.other.ID, "same")

		outcomes := raceTwo(
			func() error { return f.approve(first.ID) },
			func() error { return f.approve(second.ID) },
		)

		expectOneSuccess(t, outcomes, domain.ErrTransferAlreadyCredited)
		for i, topup := range []domain.Topup{first, second} {
			if outcomes[i] == nil {
				f.checkTopup(topup.ID, domain.TopupStatusApproved)
				f.checkBalance(topup.UserID, initialBalance+topupAmount)
			} else {
				f.checkTopup(topup.ID, domain.TopupStatusPending)
				f.checkBalance(topup.UserID, initialBalance)
			}
		}
	})

	t.Run("RollbackApprovalOnBalanceUpdate", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		topup := f.newTopup(f.customer.ID, "ref")

		constraint := f.db.Exec(
			"ALTER TABLE users ADD CONSTRAINT test_credit_failure CHECK (deposit_amount <= 100000)",
		)

		require.NoError(t, constraint.Error)

		err := f.approve(topup.ID)

		requirePGConstraint(
			t,
			err,
			"23514",
			"test_credit_failure",
		)

		f.checkTopup(topup.ID, domain.TopupStatusPending)
		f.checkBalance(f.customer.ID, initialBalance)
	})

	t.Run("ConcurrentRentalSameConsole", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		outcomes := raceTwo(
			func() error { return f.rent(f.customer.ID, f.console.ID) },
			func() error { return f.rent(f.other.ID, f.console.ID) },
		)

		expectOneSuccess(t, outcomes, domain.ErrConsoleNotAvailable)
		require.EqualValues(t, 1, f.rentalCount())
		f.checkAvailability(f.console.ID, false)
		for i, id := range []int64{f.customer.ID, f.other.ID} {
			want := initialBalance
			if outcomes[i] == nil {
				want -= rentalCost + deposit
			}
			f.checkBalance(id, want)
		}
	})

	t.Run("ConcurrentRentalLimitedBalance", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		second := f.newConsole("SECOND")
		require.NoError(t, f.db.Model(&f.customer).Update("deposit_amount", rentalCost+deposit).Error)

		outcomes := raceTwo(
			func() error { return f.rent(f.customer.ID, f.console.ID) },
			func() error { return f.rent(f.customer.ID, second.ID) },
		)

		expectOneSuccess(t, outcomes, domain.ErrInsufficientBalance)
		f.checkBalance(f.customer.ID, 0)
		f.checkAvailability(f.console.ID, outcomes[0] != nil)
		f.checkAvailability(second.ID, outcomes[1] != nil)
		require.EqualValues(t, 1, f.rentalCount())
	})

	t.Run("RollbackRentalOnInsert", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		constraint := f.db.Exec(
			"ALTER TABLE rentals ADD CONSTRAINT test_rental_insert_failure CHECK (rental_cost <> 10000)",
		)

		require.NoError(t, constraint.Error)

		err := f.rent(f.customer.ID, f.console.ID)

		requirePGConstraint(
			t,
			err,
			"23514",
			"test_rental_insert_failure",
		)

		f.checkBalance(f.customer.ID, initialBalance)
		f.checkAvailability(f.console.ID, true)
		require.Zero(t, f.rentalCount())
	})

	t.Run("ConcurrentReturnSameRental", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		rented := f.createRental()

		outcomes := raceTwo(
			func() error { return f.returnRental(rented.ID) },
			func() error { return f.returnRental(rented.ID) },
		)

		expectOneSuccess(t, outcomes, domain.ErrRentalAlreadyReturned)
		f.checkReturned(rented.ID)
		f.checkBalance(f.customer.ID, initialBalance-rentalCost)
		f.checkAvailability(f.console.ID, true)
	})

	t.Run("RollbackReturnOnConsoleUpdate", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		rented := f.createRental()

		constraint := f.db.Exec(
			"ALTER TABLE consoles ADD CONSTRAINT test_return_failure CHECK (NOT availability)",
		)

		require.NoError(t, constraint.Error)

		err := f.returnRental(rented.ID)

		requirePGConstraint(
			t,
			err,
			"23514",
			"test_return_failure",
		)

		var stored domain.Rental
		require.NoError(t, f.db.First(&stored, rented.ID).Error)
		require.Equal(t, domain.RentalStatusRented, stored.Status)
		require.Nil(t, stored.ReturnedBy)
		require.Nil(t, stored.ReturnedAt)
		f.checkBalance(f.customer.ID, initialBalance-rentalCost-deposit)
		f.checkAvailability(f.console.ID, false)
	})

	t.Run("ConcurrentCreateAndReturn", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		rented := f.createRental()

		outcomes := raceTwo(
			func() error { return f.rent(f.customer.ID, f.console.ID) },
			func() error { return f.returnRental(rented.ID) },
		)

		require.NoError(t, outcomes[1])
		f.checkReturned(rented.ID)
		if outcomes[0] == nil {
			f.checkAvailability(f.console.ID, false)
			f.checkBalance(f.customer.ID, initialBalance-2*rentalCost-deposit)
			require.EqualValues(t, 2, f.rentalCount())
		} else {
			require.ErrorIs(t, outcomes[0], domain.ErrConsoleNotAvailable)
			f.checkAvailability(f.console.ID, true)
			f.checkBalance(f.customer.ID, initialBalance-rentalCost)
			require.EqualValues(t, 1, f.rentalCount())
		}
	})

	t.Run("SnapshotConsistencyAndOverdue", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		rented := f.createRental()
		require.Equal(t, rentalCost, rented.RentalCost)
		require.Equal(t, deposit, rented.SecurityDeposit)
		require.Equal(t, 7, rented.DurationDays)
		require.True(t, rented.RentedAt.AddDate(0, 0, 7).Equal(rented.DueDate))

		_, err := repository.NewConsoleRepository(f.db).Update(
			f.ctx,
			f.console.ID,
			"UPDATED",
			deposit*2,
		)

		require.ErrorIs(t, err, domain.ErrConsoleCurrentlyRented)

		_, err = repository.NewRentalPlanRepository(f.db).UpdatePrice(f.ctx, f.plan.ID, 2*rentalCost)
		require.NoError(t, err)

		past := time.Now().UTC().Add(-24 * time.Hour)
		dates := map[string]any{
			"rented_at": past.AddDate(0, 0, -7),
			"due_date":  past,
		}
		require.NoError(t, f.db.Model(&rented).Updates(dates).Error)

		second := f.newConsole("SECOND")
		require.ErrorIs(t, f.rent(f.customer.ID, second.ID), domain.ErrOverdueRentalExists)

		filter := domain.CustomerRentalFilter{
			UserID: f.customer.ID,
			Status: domain.RentalStatusRented,
			Now:    time.Now().UTC(),
			Limit:  10,
		}

		_, total, err := f.rentals.FindAllByUserID(f.ctx, filter)
		require.NoError(t, err)
		require.Zero(t, total)

		filter.Status = domain.RentalStatusOverdue
		records, total, err := f.rentals.FindAllByUserID(f.ctx, filter)
		require.NoError(t, err)
		require.EqualValues(t, 1, total)
		require.Len(t, records, 1)
		require.Equal(t, rentalCost, records[0].RentalCost)
		require.Equal(t, deposit, records[0].SecurityDeposit)
		require.Equal(t, 7, records[0].DurationDays)

		returned, err := f.rentals.Return(f.ctx, rented.ID, f.admin.ID)
		require.NoError(t, err)
		require.Equal(t, deposit, returned.RefundedAmount)
		require.Equal(t, domain.RentalStatusReturned, returned.Rental.ComputedStatus(time.Now().UTC()))
		f.checkBalance(f.customer.ID, initialBalance-rentalCost)

		require.NoError(t, f.rent(f.customer.ID, second.ID))
		f.checkBalance(f.customer.ID, initialBalance-3*rentalCost-deposit)
	})

	t.Run("PartialUniqueIndexes", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		rented := f.createRental()
		duplicate := rented
		duplicate.ID = 0

		requirePGConstraint(
			t,
			f.db.Create(&duplicate).Error,
			"23505",
			"idx_active_console",
		)

		require.NoError(t, f.returnRental(rented.ID))
		require.NoError(t, f.rent(f.customer.ID, f.console.ID))
		first := f.newTopup(f.customer.ID, "same")
		second := f.newTopup(f.other.ID, "same")
		require.NoError(t, f.approve(first.ID))

		err := f.db.Model(&second).Update("status", domain.TopupStatusApproved).Error

		requirePGConstraint(
			t,
			err,
			"23505",
			"idx_approved_transfer",
		)

		f.checkTopup(second.ID, domain.TopupStatusPending)
	})

	t.Run("FinalBalanceReconciliation", func(t *testing.T) {
		f := newTransactionFixture(t, *target)

		first := f.newTopup(f.customer.ID, "first")
		second := f.newTopup(f.customer.ID, "second")
		rejected := f.newTopup(f.customer.ID, "rejected")

		require.NoError(t, f.approve(first.ID))
		require.NoError(t, f.approve(second.ID))

		_, err := f.topups.Reject(
			f.ctx,
			rejected.ID,
			f.admin.ID,
			"transfer mismatch",
		)

		require.NoError(t, err)
		require.ErrorIs(t, f.approve(rejected.ID), domain.ErrTopupAlreadyProcessed)
		f.checkTopup(rejected.ID, domain.TopupStatusRejected)

		rented := f.createRental()
		require.NoError(t, f.returnRental(rented.ID))
		require.NoError(t, f.rent(f.customer.ID, f.console.ID))
		var credits, charges, refunds int64

		err = f.db.Model(&domain.Topup{}).
			Where("user_id = ? AND status = ?", f.customer.ID, domain.TopupStatusApproved).
			Select("COALESCE(SUM(amount),0)").
			Scan(&credits).Error

		require.NoError(t, err)

		err = f.db.Model(&domain.Rental{}).
			Where("user_id = ?", f.customer.ID).
			Select("COALESCE(SUM(rental_cost + security_deposit),0)").
			Scan(&charges).Error

		require.NoError(t, err)

		err = f.db.Model(&domain.Rental{}).
			Where("user_id = ? AND status = ?", f.customer.ID, domain.RentalStatusReturned).
			Select("COALESCE(SUM(security_deposit),0)").
			Scan(&refunds).Error

		require.NoError(t, err)

		require.Equal(t, 2*topupAmount, credits)
		require.Equal(t, 2*(rentalCost+deposit), charges)
		require.Equal(t, deposit, refunds)
		f.checkBalance(f.customer.ID, initialBalance+credits-charges+refunds)
	})
}

func newTransactionFixture(t *testing.T, target url.URL) *transactionFixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)

	query := target.Query()
	query.Del("search_path")
	query.Set("connect_timeout", "5")

	target.RawQuery = query.Encode()
	base := openTestDB(t, ctx, target)

	var database string
	require.NoError(t, base.Raw("SELECT current_database()").Scan(&database).Error)
	require.Equal(t, strings.TrimPrefix(target.Path, "/"), database)

	var nonce [8]byte
	_, err := rand.Read(nonce[:])
	require.NoError(t, err)
	schema := fmt.Sprintf("rental_it_%x", nonce)
	require.NoError(t, base.Exec("CREATE SCHEMA "+schema).Error)

	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, base.WithContext(cleanup).Exec("DROP SCHEMA "+schema+" CASCADE").Error)
	})

	query.Set("search_path", schema)
	target.RawQuery = query.Encode()
	db := openTestDB(t, ctx, target)

	var current string
	require.NoError(t, db.Raw("SELECT current_schema()").Scan(&current).Error)
	require.Equal(t, schema, current)
	require.NoError(t, config.MigrateDB(db))

	f := &transactionFixture{
		t:       t,
		db:      db,
		ctx:     ctx,
		topups:  repository.NewTopupRepository(db),
		rentals: repository.NewRentalRepository(db),
	}

	f.customer = domain.User{
		Name:          "Customer",
		Email:         "customer@example.test",
		Password:      "fixture",
		Role:          domain.RoleCustomer,
		DepositAmount: initialBalance,
	}

	f.other = domain.User{
		Name:          "Other",
		Email:         "other@example.test",
		Password:      "fixture",
		Role:          domain.RoleCustomer,
		DepositAmount: initialBalance,
	}

	f.admin = domain.User{
		Name:     "Admin",
		Email:    "admin@example.test",
		Password: "fixture",
		Role:     domain.RoleAdmin,
	}

	f.platform = domain.Platform{
		RawgPlatformID: 15,
		Name:           "Xbox",
		Slug:           "xbox",
		Category:       "Xbox",
	}

	for _, record := range []any{&f.customer, &f.other, &f.admin, &f.platform} {
		require.NoError(t, db.Create(record).Error)
	}

	f.plan = domain.RentalPlan{
		PlatformID:   f.platform.ID,
		Name:         "Weekly",
		DurationDays: 7,
		Price:        rentalCost,
		IsActive:     true,
	}

	require.NoError(t, db.Create(&f.plan).Error)
	f.console = f.newConsole("FIRST")

	return f
}

func openTestDB(t *testing.T, ctx context.Context, target url.URL) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(
		postgres.Open(target.String()),
		&gorm.Config{
			DisableAutomaticPing: true,
			Logger:               logger.Default.LogMode(logger.Silent),
		},
	)

	require.NoError(t, err, "initialize dedicated PostgreSQL test connection")
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	require.NoError(t, pool.PingContext(ctx))

	return db.WithContext(ctx)
}

func (f *transactionFixture) newConsole(serial string) domain.Console {
	f.t.Helper()
	row := domain.Console{
		PlatformID:      f.platform.ID,
		SerialNumber:    serial,
		Availability:    true,
		SecurityDeposit: deposit,
	}

	require.NoError(f.t, f.db.Create(&row).Error)
	return row
}

func (f *transactionFixture) newTopup(userID int64, reference string) domain.Topup {
	f.t.Helper()
	row := domain.Topup{
		UserID:            userID,
		Amount:            topupAmount,
		SenderName:        "Customer",
		BankName:          "BANK",
		TransferReference: reference,
		Status:            domain.TopupStatusPending,
	}

	require.NoError(f.t, f.topups.Create(f.ctx, &row))
	return row
}

func (f *transactionFixture) approve(id int64) error {
	_, err := f.topups.Approve(f.ctx, id, f.admin.ID)
	return err
}

func (f *transactionFixture) rent(userID, consoleID int64) error {
	_, err := f.rentals.Create(
		f.ctx,
		userID,
		consoleID,
		f.plan.ID,
	)

	return err
}

func (f *transactionFixture) createRental() domain.Rental {
	f.t.Helper()

	result, err := f.rentals.Create(
		f.ctx,
		f.customer.ID,
		f.console.ID,
		f.plan.ID,
	)

	require.NoError(f.t, err)
	return result.Rental
}

func (f *transactionFixture) returnRental(id int64) error {
	_, err := f.rentals.Return(f.ctx, id, f.admin.ID)
	return err
}

func (f *transactionFixture) rentalCount() int64 {
	f.t.Helper()
	var count int64

	require.NoError(f.t, f.db.Model(&domain.Rental{}).Count(&count).Error)
	return count
}

func (f *transactionFixture) checkBalance(id, want int64) {
	f.t.Helper()
	var row domain.User

	require.NoError(f.t, f.db.First(&row, id).Error)
	require.Equal(f.t, want, row.DepositAmount)
}

func (f *transactionFixture) checkAvailability(id int64, want bool) {
	f.t.Helper()
	var row domain.Console

	require.NoError(f.t, f.db.First(&row, id).Error)
	require.Equal(f.t, want, row.Availability)
}

func (f *transactionFixture) checkTopup(id int64, want string) {
	f.t.Helper()

	var row domain.Topup
	require.NoError(f.t, f.db.First(&row, id).Error)
	require.Equal(f.t, want, row.Status)

	if want == domain.TopupStatusPending {
		require.Nil(f.t, row.VerifiedBy)
		require.Nil(f.t, row.VerifiedAt)
	} else {
		require.NotNil(f.t, row.VerifiedBy)
		require.Equal(f.t, f.admin.ID, *row.VerifiedBy)
		require.NotNil(f.t, row.VerifiedAt)
	}
}

func (f *transactionFixture) checkReturned(id int64) {
	f.t.Helper()

	var row domain.Rental
	require.NoError(f.t, f.db.First(&row, id).Error)
	require.Equal(f.t, domain.RentalStatusReturned, row.Status)
	require.NotNil(f.t, row.ReturnedBy)
	require.Equal(f.t, f.admin.ID, *row.ReturnedBy)
	require.NotNil(f.t, row.ReturnedAt)
}

// Kedua operasi mulai bersamaan agar tes memeriksa perilaku transaksi saat berebut data.
func raceTwo(first, second func() error) [2]error {
	start := make(chan struct{})
	firstDone, secondDone := make(chan error, 1), make(chan error, 1)

	go func() {
		<-start
		firstDone <- first()
	}()

	go func() {
		<-start
		secondDone <- second()
	}()

	close(start)
	return [2]error{<-firstDone, <-secondDone}
}

func expectOneSuccess(t *testing.T, outcomes [2]error, want error) {
	t.Helper()

	if outcomes[0] == nil {
		require.ErrorIs(t, outcomes[1], want)
		return
	}

	require.NoError(t, outcomes[1])
	require.ErrorIs(t, outcomes[0], want)
}

func requirePGConstraint(
	t *testing.T,
	err error,
	code, constraint string,
) {
	t.Helper()
	var pgErr *pgconn.PgError

	require.True(
		t,
		errors.As(err, &pgErr),
		"expected PostgreSQL constraint error, got %v",
		err,
	)

	require.Equal(t, code, pgErr.Code)
	require.Equal(t, constraint, pgErr.ConstraintName)
}
