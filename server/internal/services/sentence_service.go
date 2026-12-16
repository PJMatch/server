package services

import (
	"context"

	"github.com/PJMatch/server/internal/models"
	"github.com/PJMatch/server/internal/repositories"
)

type SentenceService interface {
	List(ctx context.Context) ([]models.Sentence, error)
}

type sentenceService struct {
	repo repositories.SentenceRepository
}

func NewSentenceService(repo repositories.SentenceRepository) SentenceService {
	return &sentenceService{repo: repo}
}

func (s *sentenceService) List(ctx context.Context) ([]models.Sentence, error) {
	return s.repo.ListActive(ctx)
}
