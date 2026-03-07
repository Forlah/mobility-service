# Mobility Service

A Go-based payment processing microservice that handles customer payment notifications for asset repayments, manages account balances, and records transactions. Incoming payments are validated and processed asynchronously via a concurrent worker pool.

## Approach
This service uses a layered design architecture which gives separation of concerns across four layers i.e HTTP, Service , Repository and Async Worker pool layers respectively. Hence code is testable and meets good code quality. With the help of worker pool and concurrency the payment service is built to handle large traffic influx within a short period .

## Tech Stack

- **Language:** Go 1.25
- **Database:** PostgreSQL 17.5
- **ORM:** GORM
- **Containerisation:** Docker Compose

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) (with Docker Compose)

## Getting Started

### 1. Start the database

```bash
make docker-up
```

This will launch a PostgreSQL 17.5 container running on port **5432**.

### 2. Install dependencies

```bash
make tidy
```

### 3. Seed the database

```bash
make seed
```

This creates the `accounts` and `transactions` tables and inserts three sample accounts (`GIG0001`, `GIG0002`, `GIG0003`) each with a balance of **NGN 1,000,000** (stored in kobo).

### 4. Start the server

```bash
make server
```

The server starts on `http://localhost:8484` (configured via the `HTTP_PORT` env variable in `.env`).

## API Endpoints

### `POST /payments`

Submit a payment notification for asynchronous processing.

**Request body:**

```json
{
  "customer_id": "GIG0003",
  "payment_status": "COMPLETE",
  "transaction_amount": "1000",
  "transaction_date": "2026-03-07 14:30:00",
  "transaction_reference": "VPAY25110713542114478761522003"
}
```

| Field                   | Type   | Description                                                     |
| ----------------------- | ------ | --------------------------------------------------------------- |
| `customer_id`           | string | The customer's unique identifier                                |
| `payment_status`        | string | Must be `COMPLETE`                                              |
| `transaction_amount`    | string | Amount in whole units (converted to cents internally)           |
| `transaction_date`      | string | Format `YYYY-MM-DD HH:MM:SS`, must be today and not in the past |
| `transaction_reference` | string | Unique reference; duplicates are rejected                       |

**Responses:**

| Status | Description                     |
| ------ | ------------------------------- |
| 200    | Payment notification accepted   |
| 400    | Validation error                |
| 404    | Account not found               |
| 409    | Duplicate transaction reference |
| 503    | Payment queue is full           |

**cURL example:**

```bash
curl -X POST 'http://localhost:8484/payments' \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_id": "GIG0003",
    "payment_status": "COMPLETE",
    "transaction_amount": "1000",
    "transaction_date": "2026-03-07 14:30:00",
    "transaction_reference": "VPAY25110713542114478761522003"
}'
```

---

### `GET /accounts/{customer_id}`

Retrieve account details for a customer. The balance is returned in whole units.

**Example:**

```bash
curl http://localhost:8484/accounts/GIG0001
```

**Response:**

```json
{
  "id": 1,
  "customer_id": "GIG0001",
  "term": 50,
  "balance": 1000000,
  "created_at": "2026-03-07T10:00:00Z"
}
```

---

### `GET /transactions/{transaction_reference}`

Look up a transaction by its unique reference.

**Example:**

```bash
curl http://localhost:8484/transactions/VPAY25110713542114478761522003
```

**Response:**

```json
{
  "id": 1,
  "customer_id": "GIG0003",
  "account_id": 3,
  "amount": 1000,
  "status": "COMPLETE",
  "transaction_reference": "VPAY25110713542114478761522003",
  "repayment_date": "2026-03-07 14:30:00",
  "created_at": "2026-03-07T14:30:05Z"
}
```

## Database Schema

### accounts

| Column        | Type        | Constraints      |
| ------------- | ----------- | ---------------- |
| `id`          | SERIAL      | Primary Key      |
| `customer_id` | VARCHAR(50) | NOT NULL         |
| `term`        | INT         | NOT NULL         |
| `balance`     | BIGINT      | NOT NULL (cents) |
| `created_at`  | TIMESTAMP   | DEFAULT NOW()    |

### transactions

| Column                  | Type         | Constraints |
| ----------------------- | ------------ | ----------- |
| `id`                    | SERIAL       | Primary Key |
| `customer_id`           | VARCHAR(50)  | NOT NULL    |
| `account_id`            | INT          | NOT NULL    |
| `amount`                | BIGINT       | NOT NULL    |
| `status`                | VARCHAR(50)  | NOT NULL    |
| `transaction_reference` | VARCHAR(150) | NOT NULL    |
| `repayment_date`        | VARCHAR(150) | NOT NULL    |
| `created_at`            | TIMESTAMP    | NOT NULL    |

## Available Make Commands

| Command              | Description                                  |
| -------------------- | -------------------------------------------- |
| `make docker-up`     | Start PostgreSQL container                   |
| `make docker-down`   | Stop and remove containers                   |
| `make tidy`          | Run `go mod tidy` and vendor dependencies    |
| `make seed`          | Create tables and insert sample data         |
| `make server`        | Start the HTTP server                        |
| `make test`          | Run all tests with race detection & coverage |
| `make codegen-mocks` | Regenerate mock implementations              |

## Running Tests

```bash
make test
```

Tests use the `go.uber.org/mock` framework with generated mocks located in `app/mocks/`.
