# Article Summary Persistence Implementation

## Overview
This implementation adds persistent storage for LLM-generated article summaries using a **cache-aside pattern** with Redis (L1 cache) and PostgreSQL (persistent storage).

## Architecture

### Three-Tier Caching Strategy
1. **Redis (L1 Cache)**: Fast in-memory cache with 7-day TTL
2. **PostgreSQL (Persistent Storage)**: Permanent storage for all summaries
3. **LLM Provider**: Fallback when summary not found in cache or DB

### Flow Diagram
```
Request → Check Redis → Found? → Return
                ↓ Not Found
          Check PostgreSQL → Found? → Cache to Redis → Return
                ↓ Not Found
          Call LLM → Persist to DB → Cache to Redis → Return
```

## Database Schema

### Table: `article_summaries`
| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `article_id` | UUID | Foreign key to `articles.id` (unique) |
| `summary` | TEXT | LLM-generated summary |
| `created_at` | TIMESTAMPTZ | Creation timestamp |
| `updated_at` | TIMESTAMPTZ | Last update timestamp (auto-updated) |

### Constraints
- **Foreign Key**: `article_id` references `articles(id)` with `ON DELETE CASCADE`
- **Unique Constraint**: One summary per article (`unique_article_summary`)

### Indexes
- `idx_article_summaries_article_id`: Fast lookups by article ID
- `idx_article_summaries_created_at`: Sorting/filtering by creation date

### Stored Procedures

#### `sp_upsert_article_summary(article_id UUID, summary TEXT)`
Inserts new summary or updates existing one using `ON CONFLICT` clause.

**Returns**: Complete summary record (id, article_id, summary, created_at, updated_at)

#### `sp_get_article_summary(article_id UUID)`
Retrieves summary by article ID.

**Returns**: Summary record or NULL if not found

## Implementation Details

### 1. Migration File
**File**: `migrations/002_article_summaries.sql`

Creates table, indexes, triggers, and stored procedures.

**Apply migration**:
```bash
./apply_summary_migration.sh
```

Or manually:
```bash
psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f migrations/002_article_summaries.sql
```

### 2. Repository Layer
**File**: `cmd/llm-bridge/repositories/summary_repository.go`

**Methods**:
- `UpsertArticleSummary(params, logger)`: Insert or update summary
- `GetArticleSummary(params, logger)`: Fetch summary by article ID

**Features**:
- Query logging with parameters
- Error handling with detailed logs
- Returns `nil` (not error) when summary not found

### 3. Service Layer
**File**: `cmd/llm-bridge/services/summarization_service.go`

**Modified**: `SummarizeArticles(ctx, request)`

**Cache-Aside Pattern Implementation**:
```go
For each article:
  1. Check Redis cache
     ├─ Found? → Use cached summary
     └─ Not Found
         ├─ Check PostgreSQL
         │   ├─ Found? → Cache to Redis + Use DB summary
         │   └─ Not Found → Add to summarization queue
         
  2. For articles needing summarization:
     ├─ Call LLM provider
     ├─ Persist to PostgreSQL (async)
     └─ Cache to Redis (async)
```

**Logging**:
- Redis hits/misses
- Database hits
- Persistence success/failures
- Cache population events

### 4. Main Application
**File**: `cmd/llm-bridge/main.go`

**Changes**:
- Added PostgreSQL database connection
- Created `SummaryRepository` instance
- Injected repository into `SummarizationService`

## Configuration

### Environment Variables (already configured)
```bash
DB_HOST=localhost
DB_PORT=5432
DB_USER=newsuser
DB_PASSWORD=newspass
DB_NAME=news_db
DB_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
```

## Testing

### 1. Apply Migration
```bash
./apply_summary_migration.sh
```

### 2. Start Services
```bash
./start.sh
```

### 3. Test Summarization Flow

#### First Request (LLM Call + Persist)
```bash
curl -X POST http://localhost:8081/api/v1/llm/summarize \
  -H "Content-Type: application/json" \
  -d '{
    "request_id": "test-001",
    "articles": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "title": "Sample Article",
        "description": "This is a sample article for testing summarization"
      }
    ]
  }'
```

**Expected Log Output**:
```
DEBUG: Checking cache for article summaries (total_articles=1)
DEBUG: Summary not found in Redis (article_id=550e8400-e29b-41d4-a716-446655440000)
DEBUG: No summary found in database (article_id=550e8400-e29b-41d4-a716-446655440000)
INFO:  Calling LLM for summarization (provider=ollama, count=1)
INFO:  Summarization completed successfully (count=1)
DEBUG: Summary persisted to database (article_id=550e8400-e29b-41d4-a716-446655440000)
DEBUG: Summary cached to Redis (article_id=550e8400-e29b-41d4-a716-446655440000)
```

#### Second Request (Redis Cache Hit)
Same curl command again.

**Expected Log Output**:
```
DEBUG: Checking cache for article summaries (total_articles=1)
DEBUG: Summary found in Redis cache (article_id=550e8400-e29b-41d4-a716-446655440000)
INFO:  All summaries served from cache
```

#### After Redis Flush (Database Hit + Redis Repopulation)
```bash
# Flush Redis
redis-cli FLUSHALL

# Request again
curl -X POST http://localhost:8081/api/v1/llm/summarize ...
```

**Expected Log Output**:
```
DEBUG: Checking cache for article summaries (total_articles=1)
DEBUG: Summary not found in Redis (article_id=550e8400-e29b-41d4-a716-446655440000)
DEBUG: Summary found in database, caching to Redis (article_id=550e8400-e29b-41d4-a716-446655440000)
DEBUG: Database query (sql=SELECT * FROM sp_get_article_summary($1), ...)
INFO:  All summaries served from cache
```

### 4. Verify Database Storage

```sql
-- Check summaries in database
SELECT 
    article_id, 
    LEFT(summary, 50) as summary_preview,
    created_at,
    updated_at
FROM article_summaries
ORDER BY created_at DESC;

-- Count total summaries
SELECT COUNT(*) FROM article_summaries;
```

### 5. Verify Redis Cache

```bash
# List all summary keys
redis-cli KEYS "llm:summary:*"

# Get specific summary
redis-cli GET "llm:summary:550e8400-e29b-41d4-a716-446655440000"

# Check TTL
redis-cli TTL "llm:summary:550e8400-e29b-41d4-a716-446655440000"
```

## Performance Benefits

### Before (Redis Only)
- **Cache Miss**: Direct LLM call (expensive)
- **Redis Flush**: All summaries regenerated
- **Service Restart**: Cold cache

### After (Redis + PostgreSQL)
- **Cache Miss**: Check DB first (cheap), avoid LLM call
- **Redis Flush**: Auto-repopulate from DB
- **Service Restart**: DB survives, warm cache quickly

### Metrics
- **Redis Hit**: ~1ms response time
- **DB Hit**: ~10-50ms response time
- **LLM Call**: 1-5 seconds response time

## Cost Savings

Assuming 1000 articles summarized daily:
- **Without DB**: Cache miss = 1000 LLM calls/day on restart
- **With DB**: Cache miss = 0 LLM calls, served from PostgreSQL

**LLM API Cost Reduction**: ~90-95% on cache misses

## Monitoring

### Key Metrics to Track
1. **Cache Hit Rate**: `redis_hits / total_requests`
2. **DB Hit Rate**: `db_hits / (total_requests - redis_hits)`
3. **LLM Call Rate**: `llm_calls / total_requests`
4. **Summary Storage Growth**: Monitor `article_summaries` table size

### Log Queries
```bash
# Count cache hits
grep "Summary found in Redis cache" logs/llm-bridge.log | wc -l

# Count DB hits
grep "Summary found in database" logs/llm-bridge.log | wc -l

# Count LLM calls
grep "Calling LLM for summarization" logs/llm-bridge.log | wc -l

# Count persistence operations
grep "Summary persisted to database" logs/llm-bridge.log | wc -l
```

## Maintenance

### Clean Old Summaries
```sql
-- Delete summaries older than 90 days
DELETE FROM article_summaries
WHERE created_at < CURRENT_TIMESTAMP - INTERVAL '90 days';

-- Vacuum to reclaim space
VACUUM ANALYZE article_summaries;
```

### Update Existing Summary
```sql
-- Manual update (triggers automatic updated_at change)
UPDATE article_summaries
SET summary = 'New summary text'
WHERE article_id = '550e8400-e29b-41d4-a716-446655440000';
```

## Rollback

If issues occur, rollback migration:
```sql
-- Drop stored procedures
DROP FUNCTION IF EXISTS sp_upsert_article_summary(UUID, TEXT);
DROP FUNCTION IF EXISTS sp_get_article_summary(UUID);

-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_update_article_summaries_updated_at ON article_summaries;
DROP FUNCTION IF EXISTS update_article_summaries_updated_at();

-- Drop table (cascades to indexes)
DROP TABLE IF EXISTS article_summaries;
```

## Future Enhancements

1. **Summary Versioning**: Track summary changes over time
2. **Batch Operations**: Bulk insert/fetch for better performance
3. **Summary Quality Metrics**: Store confidence scores, word counts
4. **Expiry Policy**: Auto-regenerate summaries after X days
5. **A/B Testing**: Store multiple summaries per article for comparison
