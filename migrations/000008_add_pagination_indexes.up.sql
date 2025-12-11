-- Create indexes for courses filtering and sorting
CREATE INDEX idx_courses_category ON courses(category);
CREATE INDEX idx_courses_level ON courses(level);
CREATE INDEX idx_courses_instructor_id ON courses(instructor_id);
CREATE INDEX idx_courses_is_published ON courses(is_published);
CREATE INDEX idx_courses_created_at ON courses(created_at DESC);

-- Create composite indexes for common filter combinations
CREATE INDEX idx_courses_published_category ON courses(is_published, category);
CREATE INDEX idx_courses_published_level ON courses(is_published, level);

-- Create indexes for enrollments filtering and sorting
CREATE INDEX idx_enrollments_student_id ON enrollments(student_id);
CREATE INDEX idx_enrollments_course_id ON enrollments(course_id);
CREATE INDEX idx_enrollments_progress_percent ON enrollments(progress_percent);
CREATE INDEX idx_enrollments_enrolled_at ON enrollments(enrolled_at);
CREATE INDEX idx_enrollments_completed_at ON enrollments(completed_at);

-- Create full-text search index for courses (using pg_trgm extension if available, otherwise GIN on vector)
-- Assuming we want basic ILIKE performance, we can use standard indexes or extensions. 
-- Since we used ILIKE in the query with %pattern%, standard B-tree indexes don't help much for leading wildcards.
-- However, for this implementation, we will stick to standard indexes for exact matches and sorting.
-- For true full-text search, we would typically use tsvector, but our current implementation uses ILIKE.
-- We can add pg_trgm extension for efficient ILIKE search.

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX idx_courses_title_trgm ON courses USING gin (title gin_trgm_ops);
CREATE INDEX idx_courses_description_trgm ON courses USING gin (description gin_trgm_ops);
