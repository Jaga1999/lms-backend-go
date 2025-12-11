ALTER TABLE lessons ADD COLUMN IF NOT EXISTS media_url VARCHAR(500);
ALTER TABLE lessons ADD COLUMN IF NOT EXISTS media_public_id VARCHAR(255);
ALTER TABLE lessons ADD COLUMN IF NOT EXISTS media_type VARCHAR(20);
ALTER TABLE lessons ADD COLUMN IF NOT EXISTS file_size BIGINT;
ALTER TABLE lessons ADD COLUMN IF NOT EXISTS duration INT;

-- Create index for media lookups
CREATE INDEX IF NOT EXISTS idx_lessons_media ON lessons(media_public_id) WHERE media_public_id IS NOT NULL;
