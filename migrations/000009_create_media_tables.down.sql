-- Drop triggers
DROP TRIGGER IF EXISTS media_analytics_updated_at_trigger ON media_analytics;
DROP TRIGGER IF EXISTS media_updated_at_trigger ON media;

-- Drop function
DROP FUNCTION IF EXISTS update_media_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_media_analytics_completion;
DROP INDEX IF EXISTS idx_media_analytics_user_id;
DROP INDEX IF EXISTS idx_media_analytics_media_id;
DROP INDEX IF EXISTS idx_media_public_id;
DROP INDEX IF EXISTS idx_media_type;
DROP INDEX IF EXISTS idx_media_lesson_id;

-- Drop tables
DROP TABLE IF EXISTS media_analytics;
DROP TABLE IF EXISTS media;
