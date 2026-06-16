package dao

import (
	"context"
	"eggtart-backend/internal/model"

	"gorm.io/gorm"
)

type PublicOpinionArticleRepository interface {
	Create(ctx context.Context, article *model.PublicOpinionArticle) error
}

type publicOpinionArticleRepository struct {
	db *gorm.DB
}

func NewPublicOpinionArticleRepository(db *gorm.DB) PublicOpinionArticleRepository {
	return &publicOpinionArticleRepository{db: db}
}

func (r *publicOpinionArticleRepository) Create(ctx context.Context, article *model.PublicOpinionArticle) error {
	return r.db.WithContext(ctx).Create(article).Error
}
