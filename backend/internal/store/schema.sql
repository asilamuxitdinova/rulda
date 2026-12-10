-- Applied on every start, so every statement must be safe to run again.
-- When a change can't be written that way, switch to numbered migrations.

CREATE TABLE IF NOT EXISTS signups (
    id          INTEGER PRIMARY KEY,
    contact     TEXT NOT NULL UNIQUE,  -- normalized: "+998901234567" or "@username"
    kind        TEXT NOT NULL CHECK (kind IN ('phone', 'telegram')),
    user_agent  TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL          -- RFC 3339, UTC
);
