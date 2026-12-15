package dto

import (
	"github.com/PJMatch/server/internal/models"
)

type SentenceResponse struct {
	ID           uint     `json:"id"`
	Text         string   `json:"text"`
	Glosses      []string `json:"glosses"`
	GlossesLemma []string `json:"glosses_lemma"`
}

func ToSentenceResponse(s models.Sentence) SentenceResponse {
	return SentenceResponse{
		ID:           s.ID,
		Text:         s.Text,
		Glosses:      s.Glosses,
		GlossesLemma: s.GlossesLemma,
	}
}

func ToSentenceResponseList(sentences []models.Sentence) []SentenceResponse {
	dtos := make([]SentenceResponse, len(sentences))
	for i, s := range sentences {
		dtos[i] = ToSentenceResponse(s)
	}
	return dtos
}
