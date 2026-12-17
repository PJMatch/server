package dto

import (
	"github.com/google/uuid"

	"github.com/PJMatch/server/internal/models"
)

type SignResponse struct {
	ID uuid.UUID `json:"id"`
	// Number links the sign to its reference video; null when it has none assigned
	Number     *int   `json:"number"`
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Category   string `json:"category"`
	Difficulty string `json:"difficulty"`
	// VideoURL is the video endpoint path relative to the API base
	// (e.g. "/signs/pieniadze/video"), or "" when no video is available
	VideoURL string `json:"video_url"`
}

// videoURL is computed by the caller (services.SignService.VideoURL),
// because it depends on the video files present on disk
func ToSignResponse(sign models.Sign, videoURL string) SignResponse {
	return SignResponse{
		ID:         sign.ID,
		Number:     sign.Number,
		Name:       sign.Name,
		Slug:       sign.Slug,
		Category:   sign.Category,
		Difficulty: sign.Difficulty,
		VideoURL:   videoURL,
	}
}
func ToSignResponseList(signs []models.Sign, videoURL func(models.Sign) string) []SignResponse {
	dtos := make([]SignResponse, len(signs))
	for i, s := range signs {
		dtos[i] = ToSignResponse(s, videoURL(s))
	}
	return dtos
}
