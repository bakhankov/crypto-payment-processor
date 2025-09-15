CREATE TABLE IF NOT EXISTS orders (
    id TEXT PRIMARY KEY, 
    chain TEXT, 
    token TEXT, 
    address TEXT, 
    amount numeric(78, 0), 
    paid numeric(78, 0) DEFAULT 0, 
    created_at timestamp with time zone DEFAULT current_timestamp,
    updated_at timestamp with time zone DEFAULT current_timestamp,
    expired_at timestamp with time zone, 
    status TEXT DEFAULT 'pending'
);
GRANT ALL PRIVILEGES ON orders TO :user;

CREATE TABLE IF NOT EXISTS addresses (
    address TEXT PRIMARY KEY, 
    key TEXT,
    chain_type TEXT
);
GRANT ALL PRIVILEGES ON addresses TO :user;

CREATE TABLE IF NOT EXISTS webhooks (
    order_id TEXT PRIMARY KEY,
    created_at timestamp with time zone DEFAULT current_timestamp
);
GRANT ALL PRIVILEGES ON webhooks TO :user;

CREATE TABLE IF NOT EXISTS withdrawals (
    order_id TEXT PRIMARY KEY,
    tx_hash TEXT,
    created_at timestamp with time zone DEFAULT current_timestamp
);
GRANT ALL PRIVILEGES ON withdrawals TO :user;
