package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/PJMatch/server/internal/dto"
	"github.com/PJMatch/server/internal/services"
)

type SignHandler struct {
	service services.SignService
}

func NewSignHandler(service services.SignService) *SignHandler {
	return &SignHandler{service: service}
}

func (h *SignHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/signs", h.List)
	rg.GET("/signs/:slug/video", h.Video)
	rg.HEAD("/signs/:slug/video", h.Video) // some players check size/type with HEAD first
}

func (h *SignHandler) List(c *gin.Context) {
	signs, err := h.service.List(c.Request.Context(), strings.TrimSpace(c.Query("category")), strings.TrimSpace(c.Query("search")))
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ToSignResponseList(signs, h.service.VideoURL))
}

// Video streams the sign's reference video (public, no auth). Range requests
// are supported, so players can seek and start before the whole file arrives.
func (h *SignHandler) Video(c *gin.Context) {
	path, err := h.service.VideoPath(c.Request.Context(), c.Param("slug"))
	switch {
	case errors.Is(err, services.ErrSignNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "sign not found"})
		return
	case errors.Is(err, services.ErrVideoNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "video not available for this sign"})
		return
	case err != nil:
		internalError(c, err)
		return
	}

	c.Header("Content-Type", "video/mp4")
	c.Header("Cache-Control", "public, max-age=86400")
	c.File(path)
}
