ALTER TABLE users ADD COLUMN onboarded BOOLEAN NOT NULL DEFAULT FALSE;

-- Existing histories are already usable; do not ask their owners to start over.
UPDATE users SET onboarded = TRUE
WHERE EXISTS (SELECT 1 FROM weights WHERE weights.user_id = users.id);
