DROP INDEX IF EXISTS idx_users_oauth_unique;
DROP INDEX IF EXISTS idx_users_oauth;

ALTER TABLE users DROP COLUMN IF EXISTS email_verified;
ALTER TABLE users DROP COLUMN IF EXISTS oauth_provider_id;
ALTER TABLE users DROP COLUMN IF EXISTS oauth_provider;
