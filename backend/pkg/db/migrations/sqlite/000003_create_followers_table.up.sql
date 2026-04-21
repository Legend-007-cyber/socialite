-- Follow relationships and pending requests
CREATE TABLE IF NOT EXISTS followers (
    follower_id TEXT NOT NULL,           -- who wants to follow
    following_id TEXT NOT NULL,          -- who is being followed
    status      TEXT NOT NULL DEFAULT 'pending',
                                         -- 'pending' | 'accepted'
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (follower_id, following_id),
    FOREIGN KEY (follower_id)  REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (following_id) REFERENCES users(id) ON DELETE CASCADE
);