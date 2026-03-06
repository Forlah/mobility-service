CREATE TABLE IF NOT EXISTS transactions (
    id SERIAL PRIMARY KEY,
    customer_id VARCHAR(50) NOT NULL,
    account_id INT NOT NULL,
    amount BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL,
    transaction_reference VARCHAR(150) NOT NULL,
    repayment_date VARCHAR(150) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);