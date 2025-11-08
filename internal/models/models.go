package models

// This file contains the shared data transfer objects (DTOs) used for communication
// between the microservices, as defined in the ORCHESTRATION_LLD.md.

// ClientRequest is the structure of the initial request from the client to the API Gateway.
type ClientRequest struct {
	Query     string  `json:"query"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Offset    int     `json:"offset"`
	Limit     int     `json:"limit"`
}

// SearchRequest is an alias for ClientRequest for clarity in API Gateway
type SearchRequest = ClientRequest

// SearchResponse is the final response sent from API Gateway to client
type SearchResponse struct {
	RequestID      string    `json:"request_id"`
	RankedArticles []Article `json:"articles"`
}

// LlmExtractionRequest is sent from the API Gateway to the LLM Bridge to extract intent.
type LlmExtractionRequest struct {
	RequestID string `json:"request_id"`
	Query     string `json:"query"`
}

// IntentEntity represents a single intent with its entities and requirement flag
type IntentEntity struct {
	Entities []string `json:"entities"` // Related entities for this intent
	Intent   string   `json:"intent"`   // One of: category, score, search, source, nearby
	Required bool     `json:"required"` // Whether this intent is required for the query
}

// LlmExtractionResponse is sent from the LLM Bridge back to the API Gateway.
type LlmExtractionResponse struct {
	RequestID string         `json:"request_id"`
	Data      []IntentEntity `json:"data"` // Array of intents with entities
}

// RetrievalBridgeRequest is sent from API Gateway to Retrieval Bridge Service
type RetrievalBridgeRequest struct {
	RequestID string         `json:"request_id"`
	Intents   []IntentEntity `json:"intents"`  // Array of intents to process
	Latitude  float64        `json:"latitude"` // User location if available
	Longitude float64        `json:"longitude"`
	Limit     int            `json:"limit"`
	Offset    int            `json:"offset"`
}

// RetrievalBridgeResponse is sent from Retrieval Bridge back to API Gateway
type RetrievalBridgeResponse struct {
	RequestID string    `json:"request_id"`
	Articles  []Article `json:"articles"` // Common articles across all required intents
}

// RetrievalRequest is sent from the API Gateway to the Retrieval Service.
type RetrievalRequest struct {
	RequestID   string   `json:"request_id"`
	Intent      string   `json:"intent"`
	SearchQuery string   `json:"search_query"` // Added field
	Entities    []string `json:"entities"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
	MinScore    float64  `json:"min_score"`
	Limit       int      `json:"limit"`
	Offset      int      `json:"offset"`
}

// Article is the canonical structure for a news article, used across all services.
type Article struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	URL             string   `json:"url"`
	PublicationDate string   `json:"publication_date"`
	SourceName      string   `json:"source_name"`
	Category        []string `json:"category"`
	RelevanceScore  float64  `json:"relevance_score"`
	Latitude        float64  `json:"latitude"`
	Longitude       float64  `json:"longitude"`
	LlmSummary      string   `json:"llm_summary,omitempty"` // Enriched later
}

// RetrievalResponse is sent from the Retrieval Service to the API Gateway.
type RetrievalResponse struct {
	RequestID string    `json:"request_id"`
	Articles  []Article `json:"articles"`
}

// RankingRequest is sent from the API Gateway to the Ranking Service.
type RankingRequest struct {
	RequestID string         `json:"request_id"`
	Query     string         `json:"query"`   // Original user query
	Intents   []IntentEntity `json:"intents"` // All intents for intent-based ranking
	Articles  []Article      `json:"articles"`
	Latitude  float64        `json:"latitude"`
	Longitude float64        `json:"longitude"`
}

// RankingResponse is sent from the Ranking Service back to the API Gateway.
type RankingResponse struct {
	RequestID      string    `json:"request_id"`
	RankedArticles []Article `json:"ranked_articles"` // Now with summaries
}

// LlmSummarizationRequest is sent from the Ranking Service to the LLM Bridge.
type LlmSummarizationRequest struct {
	RequestID string    `json:"request_id"`
	Articles  []Article `json:"articles"` // Articles needing summaries
}

// LlmSummarizationResponse is sent from the LLM Bridge back to the Ranking Service.
type LlmSummarizationResponse struct {
	RequestID          string    `json:"request_id"`
	SummarizedArticles []Article `json:"summarized_articles"`
}

// ClientErrorResponse is the error response structure sent to external clients (without HTTP status).
type ClientErrorResponse struct {
	Code        string `json:"code"`        // Internal error code for debugging (e.g., "INVALID_REQUEST", "LLM_EXTRACTION_FAILED")
	Message     string `json:"message"`     // Short error message for the user
	Description string `json:"description"` // Detailed error description
	RequestID   string `json:"request_id"`  // Unique request ID for tracking
}

// InternalErrorResponse is the error response structure used for internal service-to-service communication (with HTTP status).
type InternalErrorResponse struct {
	Code        string `json:"code"`        // Internal error code for debugging
	Message     string `json:"message"`     // Short error message
	Description string `json:"description"` // Detailed error description
	RequestID   string `json:"request_id"`  // Unique request ID for tracking
	HTTPStatus  int    `json:"http_status"` // HTTP status code for proper error handling
}
