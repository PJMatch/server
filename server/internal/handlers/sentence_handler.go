package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/PJMatch/server/internal/dto"
	"github.com/PJMatch/server/internal/services"
)

type SentenceHandler struct {
	service services.SentenceService
}

func NewSentenceHandler(service services.SentenceService) *SentenceHandler {
	return &SentenceHandler{service: service}
}

func (h *SentenceHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/sentences", h.List)
}

// List returns all active sentences from the dataset, ordered by id.
func (h *SentenceHandler) List(c *gin.Context) {
	sentences, err := h.service.List(c.Request.Context())
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToSentenceResponseList(sentences))
}
