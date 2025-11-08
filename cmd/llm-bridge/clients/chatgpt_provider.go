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

// ChatGPTProvider implements LLMProvider for OpenAI ChatGPT
type ChatGPTProvider struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewChatGPTProvider creates a new ChatGPT provider
func NewChatGPTProvider(apiKey, model string) *ChatGPTProvider {
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	return &ChatGPTProvider{
		apiKey:  apiKey,
		baseURL: "https://api.openai.com/v1",
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (p *ChatGPTProvider) GetProviderName() string {
	return "chatgpt"
}

func (p *ChatGPTProvider) ExtractEntitiesAndIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error) {
	chatReq := map[string]interface{}{
		"model": p.model,
		"messages": []map[string]string{
			{"role": "system", "content": prompts.ExtractionSystemPrompt},
			{"role": "user", "content": "User Query: \"" + req.Query + "\"\n\nYour JSON Response:"},
		},
		"temperature": 0.3,
	}

	jsonData, err := json.Marshal(chatReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ChatGPT API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ChatGPT API returned %d: %s", resp.StatusCode, string(body))
	}

	var chatResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return nil, fmt.Errorf("ChatGPT returned no choices")
	}

	var extractedData struct {
		Data []models.IntentEntity `json:"data"`
	}

	content := chatResp.Choices[0].Message.Content
	// Clean up markdown if present
	start := bytes.IndexByte([]byte(content), '{')
	end := bytes.LastIndexByte([]byte(content), '}')
	if start >= 0 && end > start {
		content = content[start : end+1]
	}

	if err := json.Unmarshal([]byte(content), &extractedData); err != nil {
		log.Printf("Failed to parse ChatGPT response as JSON: %s", content)
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &models.LlmExtractionResponse{
		RequestID: req.RequestID,
		Data:      extractedData.Data,
	}, nil
}

func (p *ChatGPTProvider) SummarizeArticles(ctx context.Context, articles []models.Article) ([]models.Article, error) {
	summarized := make([]models.Article, len(articles))

	for i, article := range articles {
		userPrompt := prompts.GetSummarizationPrompt(article.Title, article.Description)

		chatReq := map[string]interface{}{
			"model": p.model,
			"messages": []map[string]string{
				{"role": "system", "content": prompts.SummarizationSystemPrompt},
				{"role": "user", "content": userPrompt},
			},
			"temperature": 0.5,
			"max_tokens":  150,
		}

		jsonData, _ := json.Marshal(chatReq)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

		resp, err := p.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("ChatGPT API request failed for article %s: %w", article.ID, err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("ChatGPT API returned %d for article %s", resp.StatusCode, article.ID)
		}

		var chatResp struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}
		resp.Body.Close()

		if len(chatResp.Choices) > 0 {
			article.LlmSummary = chatResp.Choices[0].Message.Content
		} else {
			article.LlmSummary = "Summary not available"
		}

		summarized[i] = article
	}

	return summarized, nil
}
