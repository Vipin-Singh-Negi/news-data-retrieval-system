package services

import (
"context"
"fmt"
"math"
"sort"
"strings"

"news-data-retrieval-system/cmd/ranking-service/clients"
"news-data-retrieval-system/internal/logger"
"news-data-retrieval-system/internal/models"

"go.uber.org/zap"
)

type RankingService struct {
	llmClient *clients.LLMBridgeClient
}

func NewRankingService(llmClient *clients.LLMBridgeClient) *RankingService {
	return &RankingService{
		llmClient: llmClient,
	}
}

// RankArticles orchestrates summarization and ranking
func (s *RankingService) RankArticles(ctx context.Context, req models.RankingRequest, logger *logger.Logger) ([]models.Article, error) {
	// Step 1: Call LLM Bridge for summarization
	logger.Log.Debug("Calling LLM Bridge for summarization")

	summarizationResp, err := s.llmClient.SummarizeArticles(ctx, models.LlmSummarizationRequest{
RequestID: req.RequestID,
Articles:  req.Articles,
})
	if err != nil {
		return nil, fmt.Errorf("summarization failed: %w", err)
	}

	// Step 2: Apply intent-based ranking
	logger.Log.Debug("Applying intent-based ranking",
zap.Int("intent_count", len(req.Intents)))

	rankedArticles := s.rankByIntents(summarizationResp.SummarizedArticles, req.Intents, req.Latitude, req.Longitude, logger)

	return rankedArticles, nil
}

// rankByIntents applies intent-based ranking strategies
func (s *RankingService) rankByIntents(articles []models.Article, intents []models.IntentEntity, userLat, userLng float64, logger *logger.Logger) []models.Article {
	if len(intents) == 0 {
		// No intents, return articles sorted by relevance score (default)
		logger.Log.Debug("No intents provided, using default relevance score ranking")
		sort.Slice(articles, func(i, j int) bool {
return articles[i].RelevanceScore > articles[j].RelevanceScore
		})
		return articles
	}

	// Determine primary ranking strategy based on intents
	// Priority: nearby > search > score > category/source
	var primaryIntent string
	for _, intent := range intents {
		if intent.Intent == "nearby" {
			primaryIntent = "nearby"
			break
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "search" {
				primaryIntent = "search"
				break
			}
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "score" {
				primaryIntent = "score"
				break
			}
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "category" || intent.Intent == "source" {
				primaryIntent = "date"
				break
			}
		}
	}

	logger.Log.Debug("Applying ranking strategy", zap.String("primary_intent", primaryIntent))

	// Apply ranking based on primary intent
	switch primaryIntent {
	case "nearby":
		s.rankByDistance(articles, userLat, userLng)
	case "search":
		s.rankBySearch(articles, intents)
	case "score":
		s.rankByRelevanceScore(articles)
	case "date":
		s.rankByPublicationDate(articles)
	default:
		s.rankByRelevanceScore(articles)
	}

	return articles
}

// rankByDistance sorts articles by distance from user location (ascending)
func (s *RankingService) rankByDistance(articles []models.Article, userLat, userLng float64) {
	sort.Slice(articles, func(i, j int) bool {
distI := haversineDistance(userLat, userLng, articles[i].Latitude, articles[i].Longitude)
distJ := haversineDistance(userLat, userLng, articles[j].Latitude, articles[j].Longitude)
return distI < distJ
	})
}

// rankByRelevanceScore sorts articles by relevance score (descending)
func (s *RankingService) rankByRelevanceScore(articles []models.Article) {
	sort.Slice(articles, func(i, j int) bool {
return articles[i].RelevanceScore > articles[j].RelevanceScore
	})
}

// rankByPublicationDate sorts articles by publication date (descending - newest first)
func (s *RankingService) rankByPublicationDate(articles []models.Article) {
	sort.Slice(articles, func(i, j int) bool {
return articles[i].PublicationDate > articles[j].PublicationDate
	})
}

// rankBySearch sorts by combined relevance score and text matching
func (s *RankingService) rankBySearch(articles []models.Article, intents []models.IntentEntity) {
	// Extract search entities
	searchEntities := []string{}
	for _, intent := range intents {
		if intent.Intent == "search" {
			searchEntities = append(searchEntities, intent.Entities...)
		}
	}

	// Calculate combined score: relevance_score + text_match_bonus
	type scoredArticle struct {
		article       models.Article
		combinedScore float64
	}

	scoredArticles := make([]scoredArticle, len(articles))
	for i, article := range articles {
		textMatchScore := calculateTextMatchScore(article, searchEntities)
		combinedScore := article.RelevanceScore + textMatchScore
		scoredArticles[i] = scoredArticle{
			article:       article,
			combinedScore: combinedScore,
		}
	}

	// Sort by combined score
	sort.Slice(scoredArticles, func(i, j int) bool {
return scoredArticles[i].combinedScore > scoredArticles[j].combinedScore
	})

	// Extract sorted articles
	for i, sa := range scoredArticles {
		articles[i] = sa.article
	}
}

// calculateTextMatchScore calculates bonus score based on search entity matches in title/description
func calculateTextMatchScore(article models.Article, searchEntities []string) float64 {
	if len(searchEntities) == 0 {
		return 0.0
	}

	matchScore := 0.0
	articleText := strings.ToLower(article.Title + " " + article.Description)

	for _, entity := range searchEntities {
		entityLower := strings.ToLower(entity)
		// Title match: 0.3 bonus per entity
		if strings.Contains(strings.ToLower(article.Title), entityLower) {
			matchScore += 0.3
		}
		// Description match: 0.1 bonus per entity
		if strings.Contains(strings.ToLower(article.Description), entityLower) {
			matchScore += 0.1
		}
		// Count occurrences in full text: 0.05 per occurrence (max 0.2)
		occurrences := strings.Count(articleText, entityLower)
		matchScore += math.Min(float64(occurrences)*0.05, 0.2)
	}

	return matchScore
}

// haversineDistance calculates distance between two lat/lng points in kilometers
func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	// Convert to radians
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	// Haversine formula
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}
