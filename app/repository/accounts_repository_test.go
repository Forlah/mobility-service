package repository

import (
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)

	dialector := postgres.New(postgres.Config{
		Conn:       db,
		DriverName: "postgres",
	})

	gdb, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)

	cleanup := func() {
		db.Close()
	}

	return gdb, mock, cleanup
}

func Test_accountsRepository_GetAccountByCustomerID(t *testing.T) {
	gdb, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewAccountsRepository(gdb)

	t.Run("success", func(t *testing.T) {
		customerID := "gig123"

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE customer_id = $1 ORDER BY "accounts"."id" LIMIT $2`)).
			WithArgs(customerID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "customer_id", "balance"}).
				AddRow(1, customerID, 100.0),
			)

		account, err := repo.GetAccountByCustomerID(customerID)
		assert.NoError(t, err)
		assert.NotNil(t, account)
		assert.Equal(t, uint(1), account.ID)
		assert.Equal(t, customerID, account.CustomerID)
	})

	t.Run("not found", func(t *testing.T) {
		customerID := "gig404"
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE customer_id = $1 ORDER BY "accounts"."id" LIMIT $2`)).
			WithArgs(customerID, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "customer_id", "balance"}))

		account, err := repo.GetAccountByCustomerID(customerID)
		assert.NoError(t, err)
		assert.Nil(t, account)
	})

	t.Run("db error", func(t *testing.T) {
		customerID := "gigERR"
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "accounts" WHERE customer_id = $1 ORDER BY "accounts"."id" LIMIT $2`)).
			WithArgs(customerID, 1).
			WillReturnError(assert.AnError)

		account, err := repo.GetAccountByCustomerID(customerID)
		assert.Error(t, err)
		assert.Nil(t, account)
	})
}

func Test_accountsRepository_UpdateAccountBalance(t *testing.T) {
	gdb, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewAccountsRepository(gdb)

	t.Run("success", func(t *testing.T) {
		accountID := uint(1)
		newBalance := int64(150)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "accounts" SET "balance"=$1 WHERE id = $2`)).
			WithArgs(newBalance, accountID).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		err := repo.UpdateAccountBalance(accountID, newBalance)
		assert.NoError(t, err)
	})

	t.Run("db error", func(t *testing.T) {
		accountID := uint(2)
		newBalance := int64(200)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "accounts" SET "balance"=$1 WHERE id = $2`)).
			WithArgs(newBalance, accountID).
			WillReturnError(assert.AnError)
		mock.ExpectRollback()

		err := repo.UpdateAccountBalance(accountID, newBalance)
		assert.Error(t, err)
	})
}
