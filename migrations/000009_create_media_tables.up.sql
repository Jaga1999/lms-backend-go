-- Create media table
CREATE TABLE IF NOT EXISTS media (
    id SERIAL PRIMARY KEY,
    lesson_id INTEGER NOT NULL REFERENCES lessons(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL CHECK (type IN ('video', 'document', 'image')),
    public_id VARCHAR(255) NOT NULL UNIQUE,
    url TEXT NOT NULL,
    secure_url TEXT NOT NULL,
    format VARCHAR(10),
    size BIGINT NOT NULL,
    duration INTEGER, -- For videos (in seconds)
    width INTEGER,    -- For images/videos
    height INTEGER,   -- For images/videos
    thumbnail_url TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create media_analytics table for tracking video consumption
CREATE TABLE IF NOT EXISTS media_analytics (
    id SERIAL PRIMARY KEY,
    media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    watch_time INTEGER DEFAULT 0, -- Seconds watched
    completion_rate DECIMAL(5,2) DEFAULT 0.00, -- Percentage (0-100)
    last_watched_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(media_id, user_id) -- One analytics record per user per media
);

-- Create indexes for better query performance
CREATE INDEX idx_media_lesson_id ON media(lesson_id);
CREATE INDEX idx_media_type ON media(type);
CREATE INDEX idx_media_public_id ON media(public_id);
CREATE INDEX idx_media_analytics_media_id ON media_analytics(media_id);
CREATE INDEX idx_media_analytics_user_id ON media_analytics(user_id);
CREATE INDEX idx_media_analytics_completion ON media_analytics(completion_rate);

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_media_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER media_updated_at_trigger
BEFORE UPDATE ON media
FOR EACH ROW
EXECUTE FUNCTION update_media_updated_at();

CREATE TRIGGER media_analytics_updated_at_trigger
BEFORE UPDATE ON media_analytics
FOR EACH ROW
EXECUTE FUNCTION update_media_updated_at();
