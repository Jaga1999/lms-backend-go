DROP INDEX IF EXISTS idx_courses_category;
DROP INDEX IF EXISTS idx_courses_level;
DROP INDEX IF EXISTS idx_courses_instructor_id;
DROP INDEX IF EXISTS idx_courses_is_published;
DROP INDEX IF EXISTS idx_courses_created_at;
DROP INDEX IF EXISTS idx_courses_published_category;
DROP INDEX IF EXISTS idx_courses_published_level;

DROP INDEX IF EXISTS idx_enrollments_student_id;
DROP INDEX IF EXISTS idx_enrollments_course_id;
DROP INDEX IF EXISTS idx_enrollments_progress_percent;
DROP INDEX IF EXISTS idx_enrollments_enrolled_at;
DROP INDEX IF EXISTS idx_enrollments_completed_at;

DROP INDEX IF EXISTS idx_courses_title_trgm;
DROP INDEX IF EXISTS idx_courses_description_trgm;

-- We don't drop the extension as other parts might rely on it, 
-- or we can choose to drop it if we are sure. safer to leave it or cascade if owned.
-- DROP EXTENSION IF EXISTS pg_trgm;
