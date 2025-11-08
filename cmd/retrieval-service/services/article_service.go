package services

import (
	"news-data-retrieval-system/cmd/retrieval-service/repositories"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"
)

// ArticleService handles business logic for article retrieval
type ArticleService struct {
	repo   *repositories.ArticleRepository
	logger *logger.Logger
}

// NewArticleService creates a new article service
func NewArticleService(repo *repositories.ArticleRepository, log *logger.Logger) *ArticleService {
	return &ArticleService{
		repo:   repo,
		logger: log,
	}
}

// SearchArticles performs full-text search
func (s *ArticleService) SearchArticles(params repositories.SearchParams, logger *logger.Logger) ([]models.Article, error) {
	return s.repo.SearchArticles(params, logger)
}

// GetArticlesByCategory retrieves articles by category
func (s *ArticleService) GetArticlesByCategory(params repositories.CategoryParams, logger *logger.Logger) ([]models.Article, error) {
	return s.repo.GetArticlesByCategory(params, logger)
}

// GetArticlesBySource retrieves articles by source
func (s *ArticleService) GetArticlesBySource(params repositories.SourceParams, logger *logger.Logger) ([]models.Article, error) {
	return s.repo.GetArticlesBySource(params, logger)
}

// GetArticlesByScore retrieves articles by minimum score
func (s *ArticleService) GetArticlesByScore(params repositories.ScoreParams, logger *logger.Logger) ([]models.Article, error) {
	return s.repo.GetArticlesByScore(params, logger)
}

// GetNearbyArticles retrieves articles within geographic radius
func (s *ArticleService) GetNearbyArticles(params repositories.NearbyParams, logger *logger.Logger) ([]models.Article, error) {
	return s.repo.GetNearbyArticles(params, logger)
}
