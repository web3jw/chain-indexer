CREATE TABLE IF NOT EXISTS large_transfers (
    id SERIAL PRIMARY KEY,
    tx_hash TEXT UNIQUE NOT NULL,
    from_address TEXT NOT NULL,
    to_address TEXT NOT NULL,
    amount_wei NUMERIC(78,0) NOT NULL,
    block_number BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lt_from ON large_transfers(from_address);
CREATE INDEX IF NOT EXISTS idx_lt_to ON large_transfers(to_address);
CREATE INDEX IF NOT EXISTS idx_lt_block ON large_transfers(block_number);
