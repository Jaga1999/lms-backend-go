-- Add thumbnail_url column to courses table
ALTER TABLE courses ADD COLUMN thumbnail_url TEXT;
ALTER TABLE courses ADD COLUMN thumbnail_public_id VARCHAR(255);

-- Add index for faster queries
CREATE INDEX idx_courses_thumbnail ON courses(thumbnail_public_id) WHERE thumbnail_public_id IS NOT NULL;

-- Add comment
COMMENT ON COLUMN courses.thumbnail_url IS 'Cloudinary URL for course cover image (full resolution)';
COMMENT ON COLUMN courses.thumbnail_public_id IS 'Cloudinary public ID for course thumbnail';
