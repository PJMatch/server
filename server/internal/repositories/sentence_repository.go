package repositories

import (
	"context"

	"gorm.io/gorm"

	"github.com/PJMatch/server/internal/models"
)

type SentenceRepository interface {
	ListActive(ctx context.Context) ([]models.Sentence, error)
}

type sentenceRepository struct {
	db *gorm.DB
}

func NewSentenceRepository(db *gorm.DB) SentenceRepository {
	return &sentenceRepository{db: db}
}

func (r *sentenceRepository) ListActive(ctx context.Context) ([]models.Sentence, error) {
	var sentences []models.Sentence
	if err := r.db.WithContext(ctx).Where("active = ?", true).Order("id").Find(&sentences).Error; err != nil {
		return nil, err
	}
	return sentences, nil
}
