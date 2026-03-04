CREATE TABLE IF NOT EXISTS shortify_user (
    id SERIAL PRIMARY KEY,
    first_name TEXT,
    last_name TEXT,
    email TEXT,
    password TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    tier TEXT NOT NULL DEFAULT 'free'
);

CREATE TABLE IF NOT EXISTS urls (
    shortcode TEXT PRIMARY KEY,
    long_url TEXT NOT NULL,
    user_id INTEGER REFERENCES shortify_user(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_clicked_at TIMESTAMPTZ,
    active BOOLEAN NOT NULL DEFAULT TRUE
);