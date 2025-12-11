-- Remove thumbnail columns from courses table
DROP INDEX IF EXISTS idx_courses_thumbnail;
ALTER TABLE courses DROP COLUMN IF EXISTS thumbnail_public_id;
ALTER TABLE courses DROP COLUMN IF EXISTS thumbnail_url;
