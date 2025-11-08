# Low-Level Design: Synchronous Orchestration Solution

This document provides a detailed low-level design for a **synchronous, HTTP-based orchestration architecture**. The primary goals are simplicity, strong consistency, and aggressive cost control by immediately terminating processing if the client disconnects.

---

## 1. Core Principle: Synchronous Orchestration

The system operates on a single, long-lived, synchronous HTTP request path. The **API Gateway** acts as the central **Orchestrator**, managing the entire flow and blocking the client connection until the final result is ready.

- **Single Point of Control:** The API Gateway owns the business logic of the request flow.
- **Cost Control:** If the client disconnects, the API Gateway immediately detects the broken connection, interrupts the current operation, and terminates the entire downstream call chain. This prevents wasted compute, especially on expensive LLM calls.
- **Strong Consistency:** The client receives a final, complete response or an error. There are no intermediate states.
- **Simplicity:** The entire flow can be traced within a single service's logic, making debugging straightforward.

---

## 2. Service Inventory & Endpoints

| Service | Primary Responsibility | Key Endpoint/Method |
| :--- | :--- | :--- |
| **API Gateway (Orchestrator)** | Manages the synchronous request lifecycle, orchestrates the 4-step chain, and returns the final JSON. | `POST /api/v1/news/search` |
| **LLM Bridge Service** | Extracts Intent/Entities and generates summaries. | `POST /api/v1/llm/extract`<br>`POST /api/v1/llm/summarize` |
| **Retrieval Service** | Performs database queries based on intent (simulating API endpoints). | `POST /api/v1/db/retrieve` |
| **Ranking Service** | Applies ranking logic and orchestrates article summarization. | `POST /api/v1/rank` |

---

## 3. Data Structures (DTOs)

These are the primary data transfer objects passed between services.

```go
// CLIENT_REQUEST_DATA_STRUCT (Client -> API Gateway)
type ClientRequest struct {
    Query    string  `json:"query"`
    Latitude float64 `json:"latitude"`
    Longitude float64 `json:"longitude"`
    Offset   int     `json:"offset"`
    Limit    int     `json:"limit"`
}

// LLM_EXTRACTION_REQUEST_STRUCT (API Gateway -> LLM Bridge)
type LlmExtractionRequest struct {
    RequestID string `json:"request_id"`
    Query     string `json:"query"`
}

// LLM_EXTRACTION_RESPONSE_STRUCT (LLM Bridge -> API Gateway)
type LlmExtractionResponse struct {
    RequestID          string   `json:"request_id"`
    IdentifiedEntities []string `json:"identified_entities"`
    UserIntent         string   `json:"user_intent"` // e.g., "category", "search", "nearby"
    SearchQuery        string   `json:"search_query"` // Refined query for text search
}

// RETRIEVAL_REQUEST_STRUCT (API Gateway -> Retrieval Service)
type RetrievalRequest struct {
    RequestID string   `json:"request_id"`
    Intent    string   `json:"intent"`
    Entities  []string `json:"entities"`
    Latitude  float64  `json:"latitude"`
    Longitude float64  `json:"longitude"`
    MinScore  float64  `json:"min_score"`
    Limit     int      `json:"limit"`
}

// ARTICLE_STRUCT (Shared Model)
type Article struct {
    ID             string   `json:"id"`
    Title          string   `json:"title"`
    Description    string   `json:"description"`
    URL            string   `json:"url"`
    PublicationDate string   `json:"publication_date"`
    SourceName     string   `json:"source_name"`
    Category       []string `json:"category"`
    RelevanceScore float64  `json:"relevance_score"`
    Latitude       float64  `json:"latitude"`
    Longitude      float64  `json:"longitude"`
    LlmSummary     string   `json:"llm_summary,omitempty"` // Enriched later
}

// RETRIEVAL_RESPONSE_STRUCT (Retrieval Service -> API Gateway)
type RetrievalResponse struct {
    RequestID string    `json:"request_id"`
    Articles  []Article `json:"articles"`
}

// RANKING_REQUEST_STRUCT (API Gateway -> Ranking Service)
type RankingRequest struct {
    RequestID string    `json:"request_id"`
    Intent    string    `json:"intent"`
    Articles  []Article `json:"articles"`
    Latitude  float64   `json:"latitude"`
    Longitude float64   `json:"longitude"`
}

// RANKING_RESPONSE_STRUCT (Ranking Service -> API Gateway)
type RankingResponse struct {
    RequestID       string    `json:"request_id"`
    RankedArticles  []Article `json:"ranked_articles"` // Now with summaries
}

// LLM_SUMMARIZATION_REQUEST_STRUCT (Ranking Service -> LLM Bridge)
type LlmSummarizationRequest struct {
    RequestID string    `json:"request_id"`
    Articles  []Article `json:"articles"` // Articles needing summaries
}

// LLM_SUMMARIZATION_RESPONSE_STRUCT (LLM Bridge -> Ranking Service)
type LlmSummarizationResponse struct {
    RequestID      string    `json:"request_id"`
    SummarizedArticles []Article `json:"summarized_articles"`
}
```

---

## 4. Synchronous Call Chain Flow

The entire process is driven by the API Gateway holding the initial client connection open.

| Step | Orchestrator Action | Downstream Call | Blocking/Wait Time |
| :--- | :--- | :--- | :--- |
| **1. Extraction** | **API Gateway** receives client request. | **GW** calls **LLM Bridge Service** (`/extract`). | **BLOCKS:** Wait for LLM API latency ($\sim$1-5s). |
| **2. Retrieval** | **API Gateway** receives Intent/Entities. | **GW** calls **Retrieval Service** (`/retrieve`). | **BLOCKS:** Wait for DB query latency and article fetching ($\sim$50-500ms). |
| **3. Ranking & Enrichment** | **API Gateway** receives raw articles. | **GW** calls **Ranking Service** (`/rank`). | **BLOCKS:** Ranking Service blocks while it calls the LLM Bridge for article summarization. |
| **4. Summarization (Sub-Flow)** | **Ranking Service** receives articles to rank. | **Ranking Service** calls **LLM Bridge Service** (`/summarize`) for each article batch. | **CRITICAL BLOCK:** Wait for LLM API latency for summaries ($\sim$5-20+s). |
| **5. Final Response** | **API Gateway** receives the final ranked and enriched JSON array. | **GW** returns **`200 OK`** with the final JSON to the client. | Connection closes. |

---

## 5. Low-Level Service Details

### Service 1: API Gateway (Orchestrator)

-   **Responsibilities:**
    -   Expose the single public-facing endpoint (`/api/v1/news/search`).
    -   Validate incoming client requests.
    -   Generate a unique `request_id` for tracing.
    -   Execute the synchronous call chain (LLM -> Retrieval -> Ranking).
    -   Handle client disconnects gracefully.
    -   Propagate errors from downstream services to the client.
-   **Endpoint:** `POST /api/v1/news/search`
-   **Internal Logic (`searchHandler`):**
    1.  Generate `request_id`.
    2.  Get `context.Context()` from the HTTP request. This context will be used for cancellation.
    3.  **Call LLM Bridge:**
        -   Create `LlmExtractionRequest`.
        -   Make HTTP POST to `llm-bridge-service/api/v1/llm/extract`.
        -   Pass the request context to the HTTP client for cancellation propagation.
        -   If `ctx.Err()` is `context.Canceled` (client disconnected), log and terminate immediately.
        -   If HTTP call fails, return 502 Bad Gateway.
    4.  **Call Retrieval Service:**
        -   Use response from LLM Bridge to create `RetrievalRequest`.
        -   Make HTTP POST to `retrieval-service/api/v1/db/retrieve`.
        -   Pass context for cancellation.
        -   Handle errors as above.
    5.  **Call Ranking Service:**
        -   Use response from Retrieval Service to create `RankingRequest`.
        -   Make HTTP POST to `ranking-service/api/v1/rank`.
        -   Pass context for cancellation.
        -   Handle errors as above.
    6.  **Return Response:**
        -   Receive final `RankingResponse`.
        -   Respond to the client with `200 OK` and the JSON payload.

### Service 2: LLM Bridge Service

-   **Responsibilities:**
    -   Provide a robust, cached, and fault-tolerant abstraction layer over the external LLM API.
    -   Implement a cache-aside pattern for both extraction and summarization to minimize latency and cost.
    -   Handle LLM-specific error parsing, retries with exponential backoff, and circuit breaking.
-   **Endpoints:**
    -   `POST /api/v1/llm/extract`
    -   `POST /api/v1/llm/summarize`

#### Caching Strategy (Redis)

The service employs a **cache-aside** pattern using Redis to dramatically reduce the number of expensive calls to the external LLM provider.

1.  **LLM Query Extraction Cache:**
    -   **Purpose:** Caches the result of analyzing a user's query string. Queries like "tech news near SF" will produce the same intent/entities every time.
    -   **Key Schema:** `llm:extract:<sha256_hash_of_query_string>`
    -   **Value:** A JSON string of the `LlmExtractionResponse` object.
    -   **TTL (Time-To-Live):** **1 hour**. This is a short-to-medium TTL because user query patterns might change, and we may want to update the underlying LLM prompt or model, invalidating old results.

2.  **LLM Summarization Cache:**
    -   **Purpose:** Caches the generated summary for a specific news article. An article's content is immutable, so its summary should be too.
    -   **Key Schema:** `llm:summary:<article_id>`
    -   **Value:** A JSON string containing just the summary text.
    -   **TTL (Time-To-Live):** **7 days**. This is a long TTL because article content does not change. This ensures that once an article is summarized, we rarely (if ever) need to summarize it again.

---

-   **Internal Logic (`extractHandler`):**
    1.  Receive `LlmExtractionRequest`.
    2.  Generate the cache key: `key = "llm:extract:" + sha256(request.Query)`.
    3.  **Check Redis Cache (GET):**
        -   Attempt to fetch data from Redis using the `key`.
        -   If cache hit, deserialize the JSON into an `LlmExtractionResponse` struct and return it immediately.
    4.  **Cache Miss:**
        -   Execute the call to the external LLM API (e.g., OpenAI) to perform intent/entity extraction.
        -   Parse the LLM's response into an `LlmExtractionResponse` struct.
        -   **Populate Cache (SET):** Asynchronously or in a goroutine, serialize the struct to a JSON string and store it in Redis with the `key` and a **1-hour TTL**.
        -   Return the response to the API Gateway.

-   **Internal Logic (`summarizeHandler`):**
    1.  Receive `LlmSummarizationRequest` containing a batch of articles.
    2.  Initialize two lists: `cachedArticles` and `articlesToSummarize`.
    3.  For each article in the request:
        -   Generate the cache key: `key = "llm:summary:" + article.ID`.
        -   Attempt to fetch the summary from Redis.
        -   If cache hit, add the summary to the article struct and move it to the `cachedArticles` list.
        -   If cache miss, add the article to the `articlesToSummarize` list.
    4.  If `articlesToSummarize` is not empty:
        -   Make a single batch call (or parallel calls) to the external LLM API for the missing summaries.
        -   For each newly generated summary:
            -   Asynchronously store it in Redis with its corresponding key (`llm:summary:<article_id>`) and a **7-day TTL**.
            -   Add the summary to its article struct.
    5.  Combine the `cachedArticles` and the now-summarized `articlesToSummarize`.
    6.  Return `LlmSummarizationResponse` with all articles containing their summaries.

### Service 3: Retrieval Service

-   **Responsibilities:**
    -   Own the database connection.
    -   Translate abstract intents into concrete SQL/NoSQL queries.
    -   Expose a single endpoint for all data retrieval needs.
-   **Endpoint:** `POST /api/v1/db/retrieve`
-   **Internal Logic (`retrieveHandler`):**
    1.  Receive `RetrievalRequest`.
    2.  Use a `switch` statement on `request.Intent`:
        -   **case "category":** `SELECT * FROM articles WHERE category = ? ORDER BY publication_date DESC`
        -   **case "source":** `SELECT * FROM articles WHERE source_name = ? ORDER BY publication_date DESC`
        -   **case "search":** `SELECT * FROM articles WHERE title @@ to_tsquery(?) OR description @@ to_tsquery(?) ORDER BY ts_rank(...)`
        -   **case "nearby":** Use PostGIS `ST_DWithin` and `ST_Distance` to find and order articles.
        -   **case "score":** `SELECT * FROM articles WHERE relevance_score >= ? ORDER BY relevance_score DESC`
    3.  Fetch articles from the database.
    4.  Return `RetrievalResponse` with the raw articles.

### Service 4: Ranking Service

-   **Responsibilities:**
    -   Apply business logic to rank articles based on intent.
    -   Orchestrate the enrichment step by calling the LLM Bridge for summaries.
-   **Endpoint:** `POST /api/v1/rank`
-   **Internal Logic (`rankHandler`):**
    1.  Receive `RankingRequest`.
    2.  **Rank Articles:**
        -   Use a `switch` statement on `request.Intent` to sort the `request.Articles` slice in-memory.
        -   For "nearby", calculate Haversine distance for each article and sort.
        -   For "search", calculate a text matching score and combine with `relevance_score`.
        -   For others, use standard `sort.Slice`.
    3.  Take the top N articles (e.g., top 5).
    4.  **Orchestrate Summarization:**
        -   Create `LlmSummarizationRequest` with the top N articles.
        -   Make a blocking HTTP POST call to `llm-bridge-service/api/v1/llm/summarize`.
        -   If the call fails, return an error. It's acceptable to return articles without summaries in an error case, but the primary path should block.
    5.  Receive `LlmSummarizationResponse`.
    6.  Return `RankingResponse` with the final, enriched articles.

---

## 6. Error Handling and Cost Control

-   **Client Disconnect:** The API Gateway's HTTP server must be configured to detect client connection closure. In Go, the `http.Request.Context()` is automatically canceled. This context is passed down through all subsequent HTTP calls. The `net/http` client will abort the outgoing request if its context is canceled, immediately stopping the chain.
-   **Propagated Errors:** If any downstream service returns a non-2xx status code, the calling service immediately stops processing and bubbles the error up. The API Gateway will ultimately return a `502 Bad Gateway` or similar error to the client.
-   **Timeouts:** All inter-service HTTP clients must be configured with aggressive timeouts (e.g., 5s connection, 30s read/write) to prevent indefinite blocking.

```go
// Example of a cancellable HTTP client in API Gateway
httpClient := &http.Client{Timeout: 30 * time.Second}
req, _ := http.NewRequestWithContext(r.Context(), "POST", "http://ranking-service/api/v1/rank", body)
// If r.Context() is canceled (client disconnects), this call will fail immediately.
resp, err := httpClient.Do(req)
```

---

## 7. Sequence Diagram

```mermaid
sequenceDiagram
    participant Client
    participant API Gateway (Orchestrator)
    participant LLM Bridge
    participant Retrieval Service
    participant Ranking Service

    Client->>+API Gateway: POST /api/v1/news/search (body: {query, location})
    
    API Gateway->>+LLM Bridge: POST /llm/extract (body: {query})
    Note right of LLM Bridge: Check Cache, else call LLM
    LLM Bridge-->>-API Gateway: 200 OK (body: {intent, entities})
    
    API Gateway->>+Retrieval Service: POST /db/retrieve (body: {intent, entities})
    Note right of Retrieval Service: Switch on intent, query DB
    Retrieval Service-->>-API Gateway: 200 OK (body: {articles[]})
    
    API Gateway->>+Ranking Service: POST /rank (body: {intent, articles[]})
    Note right of Ranking Service: Rank articles in-memory
    
    Ranking Service->>+LLM Bridge: POST /llm/summarize (body: {top_5_articles[]})
    Note right of LLM Bridge: Check Cache, else call LLM (Batch)
    LLM Bridge-->>-Ranking Service: 200 OK (body: {summarized_articles[]})
    
    Ranking Service-->>-API Gateway: 200 OK (body: {ranked_enriched_articles[]})
    
    API Gateway-->>-Client: 200 OK (body: {final_articles[]})

```

---

## 8. Scaling Constraint Note

This solution is **CPU/Thread-Bound** at the **API Gateway**. The number of concurrent requests the system can handle is limited by the number of threads/goroutines the API Gateway can spawn to hold the long-running (5-30+ second) client connections. Scaling requires vertically scaling the API Gateway or adding more instances behind a load balancer, but capacity planning must account for the **maximum P99 latency**, not the average.