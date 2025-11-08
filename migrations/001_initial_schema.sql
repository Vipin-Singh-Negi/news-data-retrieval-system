-- migrations/001_initial_schema.sql
-- Complete database schema with all stored procedures for the news retrieval system

-- Enable required PostgreSQL extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- Create the articles table
CREATE TABLE IF NOT EXISTS articles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title TEXT NOT NULL,
    description TEXT,
    url TEXT NOT NULL,
    publication_date TIMESTAMPTZ NOT NULL,
    source_name VARCHAR(255) NOT NULL,
    category VARCHAR(100)[],
    relevance_score FLOAT NOT NULL,
    location GEOGRAPHY(POINT, 4326),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create indexes for faster queries
CREATE INDEX IF NOT EXISTS idx_articles_publication_date ON articles (publication_date DESC);
CREATE INDEX IF NOT EXISTS idx_articles_source_name ON articles (source_name);
CREATE INDEX IF NOT EXISTS idx_articles_relevance_score ON articles (relevance_score DESC);
CREATE INDEX IF NOT EXISTS idx_articles_location ON articles USING GIST (location);
CREATE INDEX IF NOT EXISTS idx_articles_category ON articles USING GIN (category);
CREATE INDEX IF NOT EXISTS idx_articles_title_search ON articles USING GIN (to_tsvector('english', title));
CREATE INDEX IF NOT EXISTS idx_articles_description_search ON articles USING GIN (to_tsvector('english', COALESCE(description, '')));

-- Stored Procedure: Insert batch of articles from JSON
CREATE OR REPLACE FUNCTION insert_articles_batch(_articles JSONB)
RETURNS void AS $$
BEGIN
    INSERT INTO articles (
        id, title, description, url, publication_date, source_name,
        category, relevance_score, location
    )
    SELECT
        (a->>'id')::UUID,
        a->>'title',
        a->>'description',
        a->>'url',
        (a->>'publication_date')::TIMESTAMPTZ,
        a->>'source_name',
        (SELECT array_agg(c)::VARCHAR(100)[] FROM jsonb_array_elements_text(a->'category') AS c),
        (a->>'relevance_score')::FLOAT,
        ST_SetSRID(ST_MakePoint((a->>'longitude')::FLOAT, (a->>'latitude')::FLOAT), 4326)
    FROM jsonb_array_elements(_articles) AS a
    ON CONFLICT (id) DO NOTHING;
END;
$$ LANGUAGE plpgsql;

-- Stored Procedure: Get articles by category
CREATE OR REPLACE FUNCTION sp_get_articles_by_category(_category VARCHAR, _limit INT, _offset INT)
RETURNS TABLE (
    id UUID, title TEXT, description TEXT, url TEXT, publication_date TIMESTAMPTZ,
    source_name VARCHAR, category VARCHAR[], relevance_score FLOAT, latitude FLOAT, longitude FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id, a.title, a.description, a.url, a.publication_date, a.source_name,
        a.category, a.relevance_score,
        ST_Y(a.location::geometry) as latitude,
        ST_X(a.location::geometry) as longitude
    FROM articles a
    WHERE _category = ANY(a.category)
    ORDER BY a.publication_date DESC
    LIMIT _limit OFFSET _offset;
END;
$$ LANGUAGE plpgsql;

-- Stored Procedure: Get articles by source
CREATE OR REPLACE FUNCTION sp_get_articles_by_source(_source_name VARCHAR, _limit INT, _offset INT)
RETURNS TABLE (
    id UUID, title TEXT, description TEXT, url TEXT, publication_date TIMESTAMPTZ,
    source_name VARCHAR, category VARCHAR[], relevance_score FLOAT, latitude FLOAT, longitude FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id, a.title, a.description, a.url, a.publication_date, a.source_name,
        a.category, a.relevance_score,
        ST_Y(a.location::geometry) as latitude,
        ST_X(a.location::geometry) as longitude
    FROM articles a
    WHERE a.source_name = _source_name
    ORDER BY a.publication_date DESC
    LIMIT _limit OFFSET _offset;
END;
$$ LANGUAGE plpgsql;

-- Stored Procedure: Get articles by minimum relevance score
CREATE OR REPLACE FUNCTION sp_get_articles_by_score(_min_score FLOAT, _limit INT, _offset INT)
RETURNS TABLE (
    id UUID, title TEXT, description TEXT, url TEXT, publication_date TIMESTAMPTZ,
    source_name VARCHAR, category VARCHAR[], relevance_score FLOAT, latitude FLOAT, longitude FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id, a.title, a.description, a.url, a.publication_date, a.source_name,
        a.category, a.relevance_score,
        ST_Y(a.location::geometry) as latitude,
        ST_X(a.location::geometry) as longitude
    FROM articles a
    WHERE a.relevance_score >= _min_score
    ORDER BY a.relevance_score DESC
    LIMIT _limit OFFSET _offset;
END;
$$ LANGUAGE plpgsql;

-- Stored Procedure: Search articles using full-text search
CREATE OR REPLACE FUNCTION sp_search_articles(_search_query TEXT, _limit INT, _offset INT)
RETURNS TABLE (
    id UUID, title TEXT, description TEXT, url TEXT, publication_date TIMESTAMPTZ,
    source_name VARCHAR, category VARCHAR[], relevance_score FLOAT, latitude FLOAT, longitude FLOAT, search_rank FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id, a.title, a.description, a.url, a.publication_date, a.source_name,
        a.category, a.relevance_score,
        ST_Y(a.location::geometry) as latitude,
        ST_X(a.location::geometry) as longitude,
        ts_rank_cd(
            to_tsvector('english', a.title || ' ' || COALESCE(a.description, '')), 
            plainto_tsquery('english', _search_query)
        )::FLOAT as search_rank
    FROM articles a
    WHERE to_tsvector('english', a.title || ' ' || COALESCE(a.description, '')) 
          @@ plainto_tsquery('english', _search_query)
    ORDER BY search_rank DESC, a.relevance_score DESC
    LIMIT _limit OFFSET _offset;
END;
$$ LANGUAGE plpgsql;

-- Stored Procedure: Get nearby articles using geospatial search
CREATE OR REPLACE FUNCTION sp_get_articles_nearby(_longitude FLOAT, _latitude FLOAT, _radius_meters FLOAT, _limit INT, _offset INT)
RETURNS TABLE (
    id UUID, title TEXT, description TEXT, url TEXT, publication_date TIMESTAMPTZ,
    source_name VARCHAR, category VARCHAR[], relevance_score FLOAT, latitude FLOAT, longitude FLOAT, distance_meters FLOAT
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        a.id, a.title, a.description, a.url, a.publication_date, a.source_name,
        a.category, a.relevance_score,
        ST_Y(a.location::geometry) as latitude,
        ST_X(a.location::geometry) as longitude,
        ST_Distance(
            a.location,
            ST_SetSRID(ST_MakePoint(_longitude, _latitude), 4326)
        )::FLOAT as distance_meters
    FROM articles a
    WHERE ST_DWithin(
        a.location,
        ST_SetSRID(ST_MakePoint(_longitude, _latitude), 4326),
        _radius_meters
    )
    ORDER BY distance_meters
    LIMIT _limit OFFSET _offset;
END;
$$ LANGUAGE plpgsql;
