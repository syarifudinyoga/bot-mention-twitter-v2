package main

import (
	"twitter-bot-v1/internal/config"
	"twitter-bot-v1/internal/handler"
	"twitter-bot-v1/internal/subscription"
	"twitter-bot-v1/internal/twitter"

	_ "twitter-bot-v1/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Twitter Incoming Crawler API
// @version 1.0
// @description Crawling incoming mentions based on subscription
// @host localhost:8089
// @BasePath /
func main() {

	cfg := config.Load()
	interval := subscription.ResolveInterval(cfg)

	client := &twitter.Client{
		BearerToken: cfg.BearerToken,
	}

	// h := &handler.Handler{
	// 	Client:   client,
	// 	Username: cfg.CrawlUsername,
	// 	Interval: interval,
	// }
	h := &handler.Handler{
		Client:       client,
		Username:     cfg.CrawlUsername,
		Interval:     interval,
		Subscription: cfg.SubscriptionType,
	}

	r := gin.Default()

	r.GET("/health", handler.Health)
	r.POST("/crawler/start", h.StartCrawler)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Run(":" + cfg.Port)
}
