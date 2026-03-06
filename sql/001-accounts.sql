CREATE TABLE IF NOT EXISTS accounts (
    id SERIAL PRIMARY KEY,
    customer_id VARCHAR(50) NOT NULL,
    term INT NOT NULL,
    balance BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);