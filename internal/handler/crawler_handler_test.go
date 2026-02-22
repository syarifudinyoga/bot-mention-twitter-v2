package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"twitter-bot-v1/internal/twitter"

	"github.com/gin-gonic/gin"
)

func TestHealth(t *testing.T) {

	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	Health(c)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestStartCrawler(t *testing.T) {

	gin.SetMode(gin.TestMode)

	client := &twitter.Client{}

	h := &Handler{
		Client:   client,
		Username: "test",
		Interval: 1,
	}

	r := gin.Default()
	r.POST("/start", h.StartCrawler)

	req, _ := http.NewRequest("POST", "/start", nil)
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
