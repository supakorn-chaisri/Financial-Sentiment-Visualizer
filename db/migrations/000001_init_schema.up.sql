
-- # คำสั่ง Up: สั่งสร้างตารางและดัชนี Index ทั้งหมดลง Supabase โดยอิงจาก URL ในความลับของคุณ
-- migrate -path db/migrations -database "postgres://YOUR_DATABASE_URL_HERE" -verbose up

CREATE TABLE IF NOT EXISTS assets (
    id SERIAL PRIMARY KEY,
    ticker VARCHAR(10) UNIQUE NOT NULL,
    name VARCHAR(100) NOT NULL,
    asset_type VARCHAR(20) NOT NULL,
    current_price NUMERIC(15, 2) NOT NULL,
    dividend_yield NUMERIC(5, 2) DEFAULT 0.00,
    p_e_ratio NUMERIC(5, 2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS social_feeds (
    id SERIAL PRIMARY KEY,
    asset_id INT REFERENCES assets(id) ON DELETE CASCADE,
    source_platform VARCHAR(50) NOT NULL,
    author VARCHAR(100) DEFAULT 'Unknown',
    content TEXT NOT NULL,
    posted_at TIMESTAMP WITH TIME ZONE NOT NULL,
    fetched_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sentiment_results (
    id SERIAL PRIMARY KEY,
    asset_id INT REFERENCES assets(id) ON DELETE CASCADE,
    feed_id INT REFERENCES social_feeds(id) ON DELETE CASCADE UNIQUE,
    sentiment_score INT NOT NULL,
    sentiment_label VARCHAR(20) NOT NULL,
    ai_summary TEXT,
    analyzed_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_feeds_asset_id ON social_feeds(asset_id);
CREATE INDEX IF NOT EXISTS idx_feeds_posted_at ON social_feeds(posted_at DESC);

