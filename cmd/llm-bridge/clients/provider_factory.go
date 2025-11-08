package clients

import (
	"fmt"
	"os"
	"strings"
)

// NewLLMProvider creates the appropriate LLM provider based on configuration
func NewLLMProvider() (LLMProvider, error) {
	providerType := strings.ToLower(os.Getenv("LLM_PROVIDER"))
	if providerType == "" {
		providerType = "ollama" // Default to Ollama
	}

	switch providerType {
	case "ollama":
		baseURL := os.Getenv("LLM_BASE_URL")
		if baseURL == "" {
			baseURL = "http://localhost:11434"
		}
		model := os.Getenv("LLM_MODEL")
		if model == "" {
			model = "mistral"
		}
		return NewOllamaProvider(baseURL, model), nil

	case "chatgpt", "openai":
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY environment variable is required for ChatGPT provider")
		}
		model := os.Getenv("LLM_MODEL")
		if model == "" {
			model = "gpt-3.5-turbo"
		}
		return NewChatGPTProvider(apiKey, model), nil

	case "claude", "anthropic":
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required for Claude provider")
		}
		model := os.Getenv("LLM_MODEL")
		if model == "" {
			model = "claude-3-haiku-20240307"
		}
		return NewClaudeProvider(apiKey, model), nil

	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s (supported: ollama, chatgpt, claude)", providerType)
	}
}
