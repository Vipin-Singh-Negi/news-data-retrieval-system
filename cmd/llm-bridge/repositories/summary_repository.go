package repositories

import (
	"database/sql"
	"fmt"

	"news-data-retrieval-system/internal/logger"

	"go.uber.org/zap"
)

// SummaryRepository handles database operations for article summaries
type SummaryRepository struct {
	db *sql.DB
}

// NewSummaryRepository creates a new SummaryRepository instance
func NewSummaryRepository(db *sql.DB) *SummaryRepository {
	return &SummaryRepository{db: db}
}

// ArticleSummary represents the article summary database model
type ArticleSummary struct {
	ID        string
	ArticleID string
	Summary   string
	CreatedAt string
	UpdatedAt string
}

// UpsertSummaryParams contains parameters for upserting article summary
type UpsertSummaryParams struct {
	ArticleID string
	Summary   string
}

// UpsertArticleSummary inserts or updates an article summary
func (r *SummaryRepository) UpsertArticleSummary(params UpsertSummaryParams, logger *logger.Logger) (*ArticleSummary, error) {
	query := `SELECT * FROM sp_upsert_article_summary($1, $2)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_article_id", params.ArticleID),
		zap.String("param2_summary_length", fmt.Sprintf("%d chars", len(params.Summary))))

	var summary ArticleSummary
	err := r.db.QueryRow(query, params.ArticleID, params.Summary).Scan(
		&summary.ID,
		&summary.ArticleID,
		&summary.Summary,
		&summary.CreatedAt,
		&summary.UpdatedAt,
	)

	if err != nil {
		logger.Log.Error("Failed to upsert article summary", zap.Error(err))
		return nil, err
	}

	logger.Log.Debug("Article summary upserted successfully",
		zap.String("article_id", summary.ArticleID),
		zap.String("summary_id", summary.ID))

	return &summary, nil
}

// GetSummaryParams contains parameters for fetching article summary
type GetSummaryParams struct {
	ArticleID string
}

// GetArticleSummary retrieves an article summary by article ID
func (r *SummaryRepository) GetArticleSummary(params GetSummaryParams, logger *logger.Logger) (*ArticleSummary, error) {
	query := `SELECT * FROM sp_get_article_summary($1)`
	logger.Log.Debug("Database query",
		zap.String("sql", query),
		zap.String("param1_article_id", params.ArticleID))

	var summary ArticleSummary
	err := r.db.QueryRow(query, params.ArticleID).Scan(
		&summary.ID,
		&summary.ArticleID,
		&summary.Summary,
		&summary.CreatedAt,
		&summary.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		logger.Log.Debug("No summary found for article",
			zap.String("article_id", params.ArticleID))
		return nil, nil
	}

	if err != nil {
		logger.Log.Error("Failed to fetch article summary", zap.Error(err))
		return nil, err
	}

	logger.Log.Debug("Article summary retrieved successfully",
		zap.String("article_id", summary.ArticleID),
		zap.String("summary_id", summary.ID))

	return &summary, nil
}
