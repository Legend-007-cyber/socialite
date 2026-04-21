-- Groups
CREATE TABLE IF NOT EXISTS groups (
    id          TEXT PRIMARY KEY,
    creator_id  TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Group members
CREATE TABLE IF NOT EXISTS group_members (
    group_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'pending',
                                         -- 'pending' | 'accepted'
    invite_by   TEXT,                    -- NULL if user requested
    PRIMARY KEY (group_id, user_id),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE
);

-- Group events
CREATE TABLE IF NOT EXISTS events (
    id          TEXT PRIMARY KEY,
    group_id    TEXT NOT NULL,
    creator_id  TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT,
    event_time  DATETIME NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id)   REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (creator_id) REFERENCES users(id)  ON DELETE CASCADE
);

-- Event responses (going / not going)
CREATE TABLE IF NOT EXISTS event_responses (
    event_id    TEXT NOT NULL,
    user_id     TEXT NOT NULL,
    response    TEXT NOT NULL,           -- 'going' | 'not_going'
    PRIMARY KEY (event_id, user_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE
);