-- Drop trigger and function first to avoid dependency issues
DROP TRIGGER IF EXISTS users_set_updated_at ON users;
DROP FUNCTION IF EXISTS set_updated_at();

-- Drop index if exists
DROP INDEX IF EXISTS idx_users_telegram_id;

-- Finally drop the table
DROP TABLE IF EXISTS users;

