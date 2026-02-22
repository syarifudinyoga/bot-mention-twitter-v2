package handler

import (
	"net/http"
	"twitter-bot-v1/internal/twitter"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Client       *twitter.Client
	Username     string
	Interval     int
	Subscription string
}

// StartCrawler godoc
// @Summary Start incoming crawler
// @Description Start monitoring incoming mentions
// @Tags crawler
// @Produce json
// @Success 200 {object} map[string]string
// @Router /crawler/start [post]
func (h *Handler) StartCrawler(c *gin.Context) {

	// h.Client.StartIncomingWorker(h.Username, h.Interval)
	h.Client.StartIncomingWorker(
		h.Username,
		h.Interval,
		h.Subscription,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "Crawler started",
	})
}

// Health godoc
// @Summary Health check
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
