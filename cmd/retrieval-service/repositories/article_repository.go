package repositories

import (
	"database/sql"

	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/lib/pq"
	"go.uber.org/zap"
)

// ArticleRepository handles database operations for articles
type ArticleRepository struct {
	db *sql.DB
}

// NewArticleRepository creates a new article repository
func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{
		db: db,
	}
}

// SearchParams holds search-specific parameters
type SearchParams struct {
	Query  string
	Limit  string
	Offset string
}

// CategoryParams holds category-specific parameters
type CategoryParams struct {
	Category string
	Limit    string
	Offset   string
}

// SourceParams holds source-specixfic parameters
type SourceParams struct {
	Source string
	Limit  string
	Offset string
}

// ScoreParams holds score-specifxic parameters
type ScoreParams struct {
	MinScore string
	Limit    string
	Offset   string
}

// NearbyParams holds nearby search parameters
type NearbyParams struct {
	Longitude string
	Latitude  string
	Radius    string
	Limit     string
	Offset    string
}

// SearchArticles retrieves articles using full-text search
func (r *ArticleRepository) SearchArticles(params SearchParams, logger *logger.Logger) ([]models.Article, error) {
	logger.Log.Debug("Executing search query",
		zap.String("query", params.Query),
		zap.String("limit", params.Limit),
		zap.String("offset", params.Offset))

	query := `SELECT * FROM sp_search_articles($1, $2, $3)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_query", params.Query),
		zap.String("param2_limit", params.Limit),
		zap.String("param3_offset", params.Offset))

	rows, err := r.db.Query(query, params.Query, params.Limit, params.Offset)
	if err != nil {
		logger.Log.Error("Database query failed", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		var searchRank float64
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.URL, &a.PublicationDate,
			&a.SourceName, pq.Array(&a.Category), &a.RelevanceScore,
			&a.Latitude, &a.Longitude, &searchRank); err != nil {
			logger.Log.Error("Failed to scan article", zap.Error(err))
			continue
		}
		articles = append(articles, a)
	}

	logger.Log.Debug("Query executed successfully", zap.Int("articles_found", len(articles)))
	return articles, nil
}

// GetArticlesByCategory retrieves articles by category
func (r *ArticleRepository) GetArticlesByCategory(params CategoryParams, logger *logger.Logger) ([]models.Article, error) {
	logger.Log.Debug("Executing category query",
		zap.String("category", params.Category),
		zap.String("limit", params.Limit),
		zap.String("offset", params.Offset))

	query := `SELECT * FROM sp_get_articles_by_category($1, $2, $3)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_category", params.Category),
		zap.String("param2_limit", params.Limit),
		zap.String("param3_offset", params.Offset))

	rows, err := r.db.Query(query, params.Category, params.Limit, params.Offset)
	if err != nil {
		logger.Log.Error("Database query failed", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.URL, &a.PublicationDate,
			&a.SourceName, pq.Array(&a.Category), &a.RelevanceScore,
			&a.Latitude, &a.Longitude); err != nil {
			logger.Log.Error("Failed to scan article", zap.Error(err))
			continue
		}
		articles = append(articles, a)
	}

	logger.Log.Debug("Query executed successfully", zap.Int("articles_found", len(articles)))
	return articles, nil
}

// GetArticlesBySource retrieves articles filtered by source
func (r *ArticleRepository) GetArticlesBySource(params SourceParams, logger *logger.Logger) ([]models.Article, error) {
	logger.Log.Debug("Executing source query",
		zap.String("source", params.Source),
		zap.String("limit", params.Limit),
		zap.String("offset", params.Offset))

	query := `SELECT * FROM sp_get_articles_by_source($1, $2, $3)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_source", params.Source),
		zap.String("param2_limit", params.Limit),
		zap.String("param3_offset", params.Offset))

	rows, err := r.db.Query(query, params.Source, params.Limit, params.Offset)
	if err != nil {
		logger.Log.Error("Database query failed", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.URL, &a.PublicationDate,
			&a.SourceName, pq.Array(&a.Category), &a.RelevanceScore,
			&a.Latitude, &a.Longitude); err != nil {
			logger.Log.Error("Failed to scan article", zap.Error(err))
			continue
		}
		articles = append(articles, a)
	}

	logger.Log.Debug("Query executed successfully", zap.Int("articles_found", len(articles)))
	return articles, nil
}

// GetArticlesByScore retrieves articles filtered by minimum relevance score
func (r *ArticleRepository) GetArticlesByScore(params ScoreParams, logger *logger.Logger) ([]models.Article, error) {
	logger.Log.Debug("Executing score query",
		zap.String("min_score", params.MinScore),
		zap.String("limit", params.Limit),
		zap.String("offset", params.Offset))

	query := `SELECT * FROM sp_get_articles_by_score($1, $2, $3)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_min_score", params.MinScore),
		zap.String("param2_limit", params.Limit),
		zap.String("param3_offset", params.Offset))

	rows, err := r.db.Query(query, params.MinScore, params.Limit, params.Offset)
	if err != nil {
		logger.Log.Error("Database query failed", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.URL, &a.PublicationDate,
			&a.SourceName, pq.Array(&a.Category), &a.RelevanceScore,
			&a.Latitude, &a.Longitude); err != nil {
			logger.Log.Error("Failed to scan article", zap.Error(err))
			continue
		}
		articles = append(articles, a)
	}

	logger.Log.Debug("Query executed successfully", zap.Int("articles_found", len(articles)))
	return articles, nil
}

// GetNearbyArticles retrieves articles within a geographic radius
func (r *ArticleRepository) GetNearbyArticles(params NearbyParams, logger *logger.Logger) ([]models.Article, error) {
	logger.Log.Debug("Executing nearby query",
		zap.String("longitude", params.Longitude),
		zap.String("latitude", params.Latitude),
		zap.String("radius", params.Radius),
		zap.String("limit", params.Limit),
		zap.String("offset", params.Offset))

	query := `SELECT * FROM sp_get_articles_nearby($1, $2, $3, $4, $5)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_longitude", params.Longitude),
		zap.String("param2_latitude", params.Latitude),
		zap.String("param3_radius", params.Radius),
		zap.String("param4_limit", params.Limit),
		zap.String("param5_offset", params.Offset))

	rows, err := r.db.Query(query, params.Longitude, params.Latitude, params.Radius, params.Limit, params.Offset)
	if err != nil {
		logger.Log.Error("Database query failed", zap.Error(err))
		return nil, err
	}
	defer rows.Close()

	var articles []models.Article
	for rows.Next() {
		var a models.Article
		var distanceMeters float64
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.URL, &a.PublicationDate,
			&a.SourceName, pq.Array(&a.Category), &a.RelevanceScore,
			&a.Latitude, &a.Longitude, &distanceMeters); err != nil {
			logger.Log.Error("Failed to scan article", zap.Error(err))
			continue
		}
		articles = append(articles, a)
	}

	logger.Log.Debug("Query executed successfully", zap.Int("articles_found", len(articles)))
	return articles, nil
}
