#!/bin/bash

# Script to apply the article_summaries migration
# Usage: ./apply_summary_migration.sh

set -e

echo "Loading environment variables..."
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
else
    echo "Warning: .env file not found, using default values"
    DB_HOST=${DB_HOST:-localhost}
    DB_PORT=${DB_PORT:-5432}
    DB_USER=${DB_USER:-newsuser}
    DB_PASSWORD=${DB_PASSWORD:-newspass}
    DB_NAME=${DB_NAME:-news_db}
fi

echo "Applying migration: 002_article_summaries.sql"
echo "Database: $DB_NAME on $DB_HOST:$DB_PORT"

PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/002_article_summaries.sql

if [ $? -eq 0 ]; then
    echo "✅ Migration applied successfully!"
    echo ""
    echo "Summary of changes:"
    echo "  - Created table: article_summaries"
    echo "  - Created indexes: idx_article_summaries_article_id, idx_article_summaries_created_at"
    echo "  - Created trigger: trigger_update_article_summaries_updated_at"
    echo "  - Created stored procedures: sp_upsert_article_summary, sp_get_article_summary"
else
    echo "❌ Migration failed!"
    exit 1
fi
