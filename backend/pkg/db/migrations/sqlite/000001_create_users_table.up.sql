-- Users table: stores all account data
CREATE TABLE IF NOT EXISTS users (
    id          TEXT PRIMARY KEY,          -- UUID
    email       TEXT UNIQUE NOT NULL,
    password    TEXT NOT NULL,             -- bcrypt hash
    first_name  TEXT NOT NULL,
    last_name   TEXT NOT NULL,
    dob         TEXT NOT NULL,             -- YYYY-MM-DD
    avatar      TEXT,                      -- file path
    nickname    TEXT,
    about_me    TEXT,
    is_public   INTEGER NOT NULL DEFAULT 1, -- 1=public, 0=private
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);