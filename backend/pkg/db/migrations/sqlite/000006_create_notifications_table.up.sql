CREATE TABLE IF NOT EXISTS notifications (
    id          TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,           -- recipient
    type        TEXT NOT NULL,
                 -- 'follow_request' | 'group_invite' | 'group_join_request' | 'event_created'
    actor_id    TEXT,                    -- who triggered it
    ref_id      TEXT,                    -- group/event/post ID
    is_read     INTEGER DEFAULT 0,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id)  REFERENCES users(id) ON DELETE CASCADE
);