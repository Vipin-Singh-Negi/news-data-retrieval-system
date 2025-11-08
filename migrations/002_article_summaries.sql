-- Migration: Create article_summaries table
-- Purpose: Store LLM-generated summaries for articles with caching support
-- Created: 2025-11-08

-- Create article_summaries table
CREATE TABLE IF NOT EXISTS article_summaries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    article_id UUID NOT NULL,
    summary TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign key constraint to articles table
    CONSTRAINT fk_article_summaries_article_id 
        FOREIGN KEY (article_id) 
        REFERENCES articles(id) 
        ON DELETE CASCADE,
    
    -- Ensure one summary per article
    CONSTRAINT unique_article_summary UNIQUE (article_id)
);

-- Create index on article_id for faster lookups
CREATE INDEX IF NOT EXISTS idx_article_summaries_article_id 
    ON article_summaries(article_id);

-- Create index on created_at for sorting/filtering
CREATE INDEX IF NOT EXISTS idx_article_summaries_created_at 
    ON article_summaries(created_at DESC);

-- Create updated_at trigger function
CREATE OR REPLACE FUNCTION update_article_summaries_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to automatically update updated_at column
CREATE TRIGGER trigger_update_article_summaries_updated_at
    BEFORE UPDATE ON article_summaries
    FOR EACH ROW
    EXECUTE FUNCTION update_article_summaries_updated_at();

-- Create stored procedure to upsert article summary
CREATE OR REPLACE FUNCTION sp_upsert_article_summary(
    _article_id UUID,
    _summary TEXT
)
RETURNS TABLE (
    id UUID,
    article_id UUID,
    summary TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    INSERT INTO article_summaries (article_id, summary)
    VALUES (_article_id, _summary)
    ON CONFLICT (article_id) 
    DO UPDATE SET 
        summary = EXCLUDED.summary,
        updated_at = CURRENT_TIMESTAMP
    RETURNING 
        article_summaries.id,
        article_summaries.article_id,
        article_summaries.summary,
        article_summaries.created_at,
        article_summaries.updated_at;
END;
$$ LANGUAGE plpgsql;

-- Create stored procedure to get article summary by article_id
CREATE OR REPLACE FUNCTION sp_get_article_summary(
    _article_id UUID
)
RETURNS TABLE (
    id UUID,
    article_id UUID,
    summary TEXT,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        s.id,
        s.article_id,
        s.summary,
        s.created_at,
        s.updated_at
    FROM article_summaries s
    WHERE s.article_id = _article_id;
END;
$$ LANGUAGE plpgsql;

COMMENT ON TABLE article_summaries IS 'Stores LLM-generated summaries for articles';
COMMENT ON COLUMN article_summaries.article_id IS 'Foreign key reference to articles table';
COMMENT ON COLUMN article_summaries.summary IS 'LLM-generated summary text';
COMMENT ON COLUMN article_summaries.created_at IS 'Timestamp when summary was first created';
COMMENT ON COLUMN article_summaries.updated_at IS 'Timestamp when summary was last updated';
