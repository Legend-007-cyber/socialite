CREATE TABLE IF NOT EXISTS followers (
    id           TEXT PRIMARY KEY,
    follower_id  TEXT NOT NULL,
    following_id TEXT NOT NULL,
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (follower_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (following_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE (follower_id, following_id)
);