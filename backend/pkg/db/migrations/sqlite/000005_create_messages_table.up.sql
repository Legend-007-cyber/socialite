-- Private messages between users
CREATE TABLE IF NOT EXISTS messages (
    id          TEXT PRIMARY KEY,
    sender_id   TEXT NOT NULL,
    receiver_id TEXT,                   -- NULL for group messages
    group_id    TEXT,                   -- NULL for private messages
    content     TEXT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sender_id)   REFERENCES users(id)  ON DELETE CASCADE,
    FOREIGN KEY (receiver_id) REFERENCES users(id)  ON DELETE SET NULL,
    FOREIGN KEY (group_id)    REFERENCES groups(id) ON DELETE CASCADE
);