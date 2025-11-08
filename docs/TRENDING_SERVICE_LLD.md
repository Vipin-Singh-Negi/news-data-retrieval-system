# Low-Level Design: Asynchronous Trending Service

This document provides a detailed low-level design for the **Trending News Feed**, a bonus requirement. This system is designed as an **asynchronous, event-driven architecture** that runs alongside the primary synchronous orchestration for search. Its goal is to process user engagement events in the background to calculate and serve location-based trending news feeds efficiently.

---

## 1. Core Principle: Asynchronous & Event-Driven

The Trending Service operates independently of the main request/response cycle for news searches. This separation is critical because calculating trending data is a background process, not something that should block a user's real-time request.

-   **Decoupled Architecture:** The API Gateway accepts user engagement events and immediately publishes them to a Kafka topic, without waiting for them to be processed. This is a "fire-and-forget" model.
-   **Background Processing:** A dedicated `Trending Service` consumes these events asynchronously, processes them, and updates trending scores.
-   **High Scalability:** The event ingestion and processing pipeline can be scaled independently of the main search functionality, allowing it to handle a massive volume of user events.
-   **Data-Driven:** The trending feed is generated from pre-calculated scores, making the retrieval process fast and efficient.

---

## 2. Service Inventory & Components

| Component | Primary Responsibility | Key Endpoint/Method/Topic |
| :--- | :--- | :--- |
| **API Gateway** | Ingests user events and serves the final trending feed. | `POST /api/v1/events`<br>`GET /api/v1/trending` |
| **Kafka** | Acts as a durable, scalable buffer for incoming user events. | Topic: `user-events` |
| **Trending Service** | Consumes user events, calculates trending scores, and serves the feed. | Consumes `user-events` topic. |
| **Database (PostgreSQL)** | Persists user events and stores calculated trending scores. | New Tables: `user_events`, `article_trending_scores` |
| **Cache (Redis)** | Caches the final trending feeds for different geographic locations. | Uses Redis's Geospatial features or simple key-value. |

---

## 3. Data Structures & Database Schema

### API & Kafka DTOs

```go
// USER_EVENT_REQUEST (Client -> API Gateway -> Kafka)
type UserEvent struct {
    RequestID   string  `json:"request_id"` // Optional, for tracing
    UserID      string  `json:"user_id"`
    ArticleID   string  `json:"article_id"`
    EventType   string  `json:"event_type"` // "view", "click", "share", "bookmark"
    Latitude    float64 `json:"latitude"`
    Longitude   float64 `json:"longitude"`
    Timestamp   int64   `json:"timestamp"` // UNIX timestamp
}

// TRENDING_ARTICLE_RESPONSE (Trending Service -> API Gateway -> Client)
type TrendingArticle struct {
    Article
    TrendingScore float64 `json:"trending_score"`
    DistanceKM    float64 `json:"distance_km,omitempty"`
}
```

### Database Schema (PostgreSQL)

```sql
-- Table to store raw user engagement events
CREATE TABLE user_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    article_id UUID NOT NULL,
    event_type VARCHAR(20) NOT NULL, -- 'view', 'click', 'share', 'bookmark'
    location GEOGRAPHY(POINT, 4326), -- Store location for geospatial queries
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (article_id) REFERENCES articles(id)
);

-- Create a spatial index for efficient location-based queries
CREATE INDEX idx_user_events_location ON user_events USING GIST (location);

-- Table to store the calculated trending scores for articles
CREATE TABLE article_trending_scores (
    article_id UUID PRIMARY KEY,
    trending_score FLOAT NOT NULL,
    last_calculated_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (article_id) REFERENCES articles(id)
);
```

---

## 4. Asynchronous Flows

### Flow 1: Event Ingestion

```mermaid
sequenceDiagram
    participant Client
    participant API Gateway
    participant Kafka

    Client->>+API Gateway: POST /api/v1/events (body: UserEvent)
    Note right of API Gateway: Validate event data
    API Gateway->>Kafka: Publish UserEvent to 'user-events' topic
    API Gateway-->>-Client: 202 Accepted
```

### Flow 2: Event Processing & Score Calculation (Background)

```mermaid
sequenceDiagram
    participant Kafka
    participant Trending Service
    participant Database

    loop Every 10 minutes (Background Job)
        Trending Service->>+Database: Read recent events from user_events table
        Note right of Trending Service: Apply Trending Algorithm (Weight, Recency, Geo)
        Trending Service->>Database: UPSERT calculated scores into article_trending_scores
    end

    Kafka->>+Trending Service: Consume from 'user-events' topic
    Trending Service->>+Database: INSERT event into user_events table
```

### Flow 3: Trending Feed Retrieval

```mermaid
sequenceDiagram
    participant Client
    participant API Gateway
    participant Trending Service
    participant Redis Cache
    participant Database

    Client->>+API Gateway: GET /trending?lat=...&lon=...
    API Gateway->>+Trending Service: GET /internal/trending?lat=...&lon=...
    
    Trending Service->>+Redis Cache: Check for cached feed for this location
    alt Cache Hit
        Redis Cache-->>-Trending Service: Return cached trending feed
    else Cache Miss
        Trending Service->>+Database: Query articles and join with article_trending_scores
        Note right of Trending Service: Filter by location, rank by score
        Database-->>-Trending Service: Return ranked list of trending articles
        Trending Service->>Redis Cache: Store the new feed with a TTL (e.g., 5 minutes)
    end
    
    Trending Service-->>-API Gateway: Return final trending feed
    API Gateway-->>-Client: 200 OK (body: {articles: TrendingArticle[]})
```

---

## 5. Low-Level Service Details

### API Gateway

-   **`POST /api/v1/events` Handler:**
    1.  Receives the `UserEvent` from the client.
    2.  Performs basic validation (e.g., ensure required fields are present).
    3.  Serializes the event to JSON.
    4.  Uses a Kafka producer to publish the message to the `user-events` topic. This is an asynchronous call.
    5.  Immediately returns `202 Accepted` to the client.
-   **`GET /api/v1/trending` Handler:**
    1.  Receives `lat`, `lon`, and `limit` query parameters.
    2.  Makes a synchronous HTTP call to the `Trending Service`'s internal endpoint.
    3.  Forwards the response from the `Trending Service` to the client.

### Trending Service

-   **Kafka Consumer:**
    -   A consumer group continuously reads from the `user-events` topic.
    -   For each message, it deserializes the `UserEvent` and inserts it into the `user_events` database table. This provides a durable log of all user interactions.
-   **Background Job (Score Calculator):**
    -   Runs periodically (e.g., using a cron library like `gocron`).
    -   Queries the `user_events` table for events within a recent time window (e.g., the last 24 hours).
    -   For each article, it calculates a `trending_score` using the defined algorithm.
    -   It performs a batch `UPSERT` (or `INSERT ... ON CONFLICT UPDATE`) into the `article_trending_scores` table.
-   **API Handler (`/internal/trending`):**
    1.  Receives `lat`, `lon` from the API Gateway.
    2.  Calculates a geohash or grid cell ID from the coordinates to use as a cache key.
    3.  Checks Redis for a cached result for this key.
    4.  If cache miss:
        -   Executes a SQL query that joins `articles` with `article_trending_scores`.
        -   Uses PostGIS functions to filter articles within a certain radius of the user's location.
        -   Ranks the results by `trending_score` descending.
        -   Takes the top N results.
        -   Stores the result set in Redis with a 5-minute TTL.
    5.  Returns the final list of `TrendingArticle` objects.

---

## 6. Trending Algorithm

The trending score for an article is a sum of the scores of its recent events.

`TrendingScore = Σ(EventWeight × RecencyDecay × GeoProximity)`

-   **Event Weight:** Different interactions have different values.
    -   `view`: 1
    -   `click`: 2
    -   `share`: 5
    -   `bookmark`: 4
-   **Recency Decay:** Events that happened more recently are more important.
    -   Formula: `e^(-hours_since_event / 24)`
    -   An event from 1 hour ago has a decay factor of ~0.96. An event from 24 hours ago has a factor of ~0.37.
-   **Geographical Proximity:** Events that happened closer to the user's current location are more relevant.
    -   Formula: `1 / (1 + distance_km / 10)`
    -   An event at the same location has a proximity factor of 1. An event 10km away has a factor of 0.5.

---

## 7. Caching Strategy for Trending Feeds

-   **Geospatial Segmentation:** To cache feeds effectively, we can't use raw lat/lon. Instead, we map coordinates to a grid.
-   **Geohashing:** A geohash is a string that represents a geographic bounding box. We can use the user's lat/lon to generate a geohash of a certain precision (e.g., precision 5 covers a ~4.9km x 4.9km area).
-   **Cache Key:** The geohash becomes the cache key.
    -   Example Key: `trending:feed:9q8yy`
-   **Process:**
    1.  User requests trending for `lat: 37.77, lon: -122.41`.
    2.  Generate geohash (e.g., `9q8yy`).
    3.  Check Redis for key `trending:feed:9q8yy`.
    4.  If miss, calculate the feed for that region, then store the result in Redis with that key and a 5-minute TTL.
-   **Benefit:** Thousands of users in the same geographic area (e.g., downtown San Francisco) will all hit the same cache entry, dramatically reducing database load.