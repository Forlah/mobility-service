package repository

import (
	"mobility-app/models"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func Test_transactionRepository_CreateTransaction(t *testing.T) {
	gdb, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewTransactionsRepository(gdb)

	t.Run("success", func(t *testing.T) {
		transaction := &models.Transaction{
			AccountID:            1,
			Amount:               100.0,
			TransactionReference: "txn123",
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "transactions" ("customer_id","account_id","amount","status","transaction_reference","repayment_date","created_at") VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING "id"`)).
			WithArgs(transaction.CustomerID, transaction.AccountID, transaction.Amount, transaction.Status, transaction.TransactionReference, transaction.RepaymentDate, sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
		mock.ExpectCommit()

		err := repo.CreateTransaction(transaction)
		assert.NoError(t, err)
	})
}

func Test_transactionRepository_GetTransactionByReference(t *testing.T) {
	gdb, mock, cleanup := setupMockDB(t)
	defer cleanup()

	repo := NewTransactionsRepository(gdb)

	t.Run("success", func(t *testing.T) {
		transactionReference := "txn123"

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "transactions" WHERE transaction_reference = $1 ORDER BY "transactions"."id" LIMIT $2`)).
			WithArgs(transactionReference, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "customer_id", "account_id", "amount", "status", "transaction_reference", "repayment_date", "created_at"}).
				AddRow(1, "gig123", 1, 100.0, "pending", transactionReference, "2026-03-31", time.Now()),
			)

		transaction, err := repo.GetTransactionByReference(transactionReference)
		assert.NoError(t, err)
		assert.NotNil(t, transaction)
		assert.Equal(t, uint(1), transaction.ID)
		assert.Equal(t, transactionReference, transaction.TransactionReference)
	})

	t.Run("not found", func(t *testing.T) {
		transactionReference := "txn404"
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "transactions" WHERE transaction_reference = $1 ORDER BY "transactions"."id" LIMIT $2`)).
			WithArgs(transactionReference, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "customer_id", "account_id", "amount", "status", "transaction_reference", "repayment_date", "created_at"}))

		transaction, err := repo.GetTransactionByReference(transactionReference)
		assert.NoError(t, err)
		assert.Nil(t, transaction)
	})

	t.Run("db error", func(t *testing.T) {
		transactionReference := "txnERR"
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "transactions" WHERE transaction_reference = $1 ORDER BY "transactions"."id" LIMIT $2`)).
			WithArgs(transactionReference, 1).
			WillReturnError(assert.AnError)

		transaction, err := repo.GetTransactionByReference(transactionReference)
		assert.Error(t, err)
		assert.Nil(t, transaction)
	})
}
