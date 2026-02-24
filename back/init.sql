CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    user_id BIGINT DEFAULT 1,
    name TEXT NOT NULL,
    sku TEXT UNIQUE NOT NULL,
    barcode TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    deleted_at TIMESTAMPTZ 
);

CREATE TABLE IF NOT EXISTS movements (
    id SERIAL PRIMARY KEY,
    item_id INTEGER REFERENCES items(id),
    type TEXT CHECK (type IN ('in', 'out')),
    qty INTEGER NOT NULL,
    created_at TIMESTAMPTZ DEFAULT now()
);