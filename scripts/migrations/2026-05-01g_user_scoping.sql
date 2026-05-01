-- Migration: per-user data isolation. Adds user_id to backtests,
-- optimizations, alerts; seeds the demo user (Keivan / 1234) and
-- assigns every existing row to them.
--
-- The Go side requires every read/write on these tables to pass a
-- user_id; without backfilling, the existing rows would be invisible
-- to all users.
--
-- Idempotent: safe to re-run.

BEGIN;

------------------------------------------------------------------------
-- 0) Make sure the users table exists (the Go schema bootstrap covers
--    fresh installs, but on existing databases we need to be defensive).
------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL       PRIMARY KEY,
    first_name    VARCHAR(255) NOT NULL,
    last_name     VARCHAR(255) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at    TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

------------------------------------------------------------------------
-- 1) Seed the demo user. Idempotent — if already present, just refresh
--    name / password hash. Bcrypt hash below is for the literal
--    password "1234"; intentionally weak for local dev only.
------------------------------------------------------------------------

INSERT INTO users (first_name, last_name, email, password_hash)
VALUES ('Keivan', 'Ipchi Hagh', 'keivanipchihagh@gmail.com',
        '$2a$10$YUnLokdRSGECVtZBF.8kYubJdARpRV8HC.vdBY4W4p8NI6jR9XsHi')
ON CONFLICT (email) DO UPDATE
   SET first_name    = EXCLUDED.first_name,
       last_name     = EXCLUDED.last_name,
       password_hash = EXCLUDED.password_hash;

------------------------------------------------------------------------
-- 2) Add user_id to user-scoped tables and backfill to the seed user.
--    Steps for each table:
--      a) ADD COLUMN IF NOT EXISTS (nullable initially)
--      b) UPDATE rows where NULL → seed user
--      c) ALTER COLUMN SET NOT NULL
--      d) Add FK + index
------------------------------------------------------------------------

DO $$
DECLARE
    seed_user_id INT;
BEGIN
    SELECT id INTO seed_user_id
      FROM users
     WHERE email = 'keivanipchihagh@gmail.com';

    -- backtests --------------------------------------------------------
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'backtests') THEN
        ALTER TABLE backtests ADD COLUMN IF NOT EXISTS user_id INTEGER;
        UPDATE backtests SET user_id = seed_user_id WHERE user_id IS NULL;
        ALTER TABLE backtests ALTER COLUMN user_id SET NOT NULL;

        IF NOT EXISTS (
            SELECT 1 FROM pg_constraint
             WHERE conname = 'backtests_user_id_fkey'
        ) THEN
            ALTER TABLE backtests
              ADD CONSTRAINT backtests_user_id_fkey
              FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
        END IF;

        CREATE INDEX IF NOT EXISTS backtests_user_id_idx ON backtests(user_id);
    END IF;

    -- optimizations ----------------------------------------------------
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'optimizations') THEN
        ALTER TABLE optimizations ADD COLUMN IF NOT EXISTS user_id INTEGER;
        UPDATE optimizations SET user_id = seed_user_id WHERE user_id IS NULL;
        ALTER TABLE optimizations ALTER COLUMN user_id SET NOT NULL;

        IF NOT EXISTS (
            SELECT 1 FROM pg_constraint
             WHERE conname = 'optimizations_user_id_fkey'
        ) THEN
            ALTER TABLE optimizations
              ADD CONSTRAINT optimizations_user_id_fkey
              FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
        END IF;

        CREATE INDEX IF NOT EXISTS optimizations_user_id_idx ON optimizations(user_id);
    END IF;

    -- alerts -----------------------------------------------------------
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'alerts') THEN
        ALTER TABLE alerts ADD COLUMN IF NOT EXISTS user_id INTEGER;
        UPDATE alerts SET user_id = seed_user_id WHERE user_id IS NULL;
        ALTER TABLE alerts ALTER COLUMN user_id SET NOT NULL;

        IF NOT EXISTS (
            SELECT 1 FROM pg_constraint
             WHERE conname = 'alerts_user_id_fkey'
        ) THEN
            ALTER TABLE alerts
              ADD CONSTRAINT alerts_user_id_fkey
              FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
        END IF;

        CREATE INDEX IF NOT EXISTS alerts_user_id_idx ON alerts(user_id);
    END IF;
END $$;

COMMIT;
