CREATE TABLE IF NOT EXISTS event_responses (
    event_id TEXT NOT NULL,
    user_id  TEXT NOT NULL,
    response TEXT NOT NULL, -- 'going' | 'not_going'
    PRIMARY KEY (event_id, user_id),
    FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE
);
