package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"news-data-retrieval-system/internal/models"
	"news-data-retrieval-system/internal/prompts"
)

// OllamaProvider implements LLMProvider for Ollama
type OllamaProvider struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewOllamaProvider creates a new Ollama provider
func NewOllamaProvider(baseURL, model string) *OllamaProvider {
	if baseURL == "" {
		baseURL = "http://localhost:11434" // Ollama default port
	}
	if model == "" {
		model = "mistral"
	}

	return &OllamaProvider{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (p *OllamaProvider) GetProviderName() string {
	return "ollama"
}

func (p *OllamaProvider) ExtractEntitiesAndIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error) {
	prompt := prompts.GetExtractionPrompt(req.Query)

	ollamaReq := map[string]interface{}{
		"model":  p.model,
		"prompt": prompt,
		"stream": false,
	}

	jsonData, err := json.Marshal(ollamaReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("LLM API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("LLM API returned %d: %s", resp.StatusCode, string(body))
	}

	var ollamaResp struct {
		Response string `json:"response"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return nil, fmt.Errorf("failed to decode LLM response: %w", err)
	}

	if ollamaResp.Response == "" {
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// Parse the JSON content from LLM
	var extractedData struct {
		Data []models.IntentEntity `json:"data"`
	}

	// Clean up the response - sometimes LLMs add markdown formatting
	content := ollamaResp.Response
	// Try to find JSON in the response
	start := bytes.IndexByte([]byte(content), '{')
	end := bytes.LastIndexByte([]byte(content), '}')
	if start >= 0 && end > start {
		content = content[start : end+1]
	}

	if err := json.Unmarshal([]byte(content), &extractedData); err != nil {
		log.Printf("Failed to parse LLM response as JSON: %s", content)
		return nil, fmt.Errorf("failed to parse LLM JSON: %w", err)
	}

	return &models.LlmExtractionResponse{
		RequestID: req.RequestID,
		Data:      extractedData.Data,
	}, nil
}

func (p *OllamaProvider) SummarizeArticles(ctx context.Context, articles []models.Article) ([]models.Article, error) {
	summarized := make([]models.Article, len(articles))

	for i, article := range articles {
		prompt := prompts.GetSummarizationPrompt(article.Title, article.Description)

		ollamaReq := map[string]interface{}{
			"model":  p.model,
			"prompt": prompt,
			"stream": false,
		}

		jsonData, err := json.Marshal(ollamaReq)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request: %w", err)
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("LLM API request failed for article %s: %w", article.ID, err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("LLM API returned %d for article %s", resp.StatusCode, article.ID)
		}

		var ollamaResp struct {
			Response string `json:"response"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode LLM response: %w", err)
		}
		resp.Body.Close()

		if ollamaResp.Response != "" {
			article.LlmSummary = ollamaResp.Response
		} else {
			article.LlmSummary = "Summary not available"
		}

		summarized[i] = article
	}

	return summarized, nil
}
