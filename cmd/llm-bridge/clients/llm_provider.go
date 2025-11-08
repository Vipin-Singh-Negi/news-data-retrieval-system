package clients

import (
	"context"
	"news-data-retrieval-system/internal/models"
)

// LLMProvider is an interface that abstracts different LLM providers
// This allows easy switching between Ollama, ChatGPT, Claude, etc.
type LLMProvider interface {
	// ExtractEntitiesAndIntent extracts structured information from a query
	ExtractEntitiesAndIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error)

	// SummarizeArticles generates summaries for a batch of articles
	SummarizeArticles(ctx context.Context, articles []models.Article) ([]models.Article, error)

	// GetProviderName returns the name of the provider (e.g., "ollama", "chatgpt", "claude")
	GetProviderName() string
}
