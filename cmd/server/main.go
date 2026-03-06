package main

import (
	"context"
	"fmt"
	"log"
	"mobility-app/app/api"
	"mobility-app/app/api/accounts"
	"mobility-app/app/api/payments"
	"mobility-app/app/api/transactions"
	"mobility-app/app/repository"
	"mobility-app/service"
	"mobility-app/worker"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	// signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize database connection
	db, close := repository.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer close()

	accountsRepo := repository.NewAccountsRepository(db)
	transactionsRepo := repository.NewTransactionsRepository(db)

	paymentQueue := make(chan api.PaymentNotificationRequest, 50000)

	// Initialize handlers
	paymentsHandler := payments.NewPaymentsHandler(accountsRepo, transactionsRepo, paymentQueue)
	transactionsHandler := transactions.NewTransactionsHandler(transactionsRepo)
	accountsHandler := accounts.NewAccountsHandler(accountsRepo)

	paymentService := service.NewPaymentService(accountsRepo, transactionsRepo)

	go func() {
		log.Println("Starting payment workers...")
		worker.RunPaymentWorkers(paymentQueue, paymentService)
	}()

	// Set up routing
	mux := http.NewServeMux()

	mux.HandleFunc("POST /payments", paymentsHandler.HandleCustomerPaymentNotification)
	mux.HandleFunc("GET /transactions/{transaction_reference}", transactionsHandler.HandleGetByTransactionReference)
	mux.HandleFunc("GET /accounts/{customer_id}", accountsHandler.HandleGetByCustomerID)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: mux,
	}

	// Start the server
	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %s", err)
		}

		log.Println("Server stopped gracefully")
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")
	srv.Shutdown(ctx)
	stop()
}
