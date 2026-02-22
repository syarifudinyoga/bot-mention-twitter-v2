package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	BearerToken        string
	CrawlUsername      string
	SubscriptionType   string
	IntervalBasic      int
	IntervalPro        int
	IntervalEnterprise int
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		Port:               os.Getenv("PORT"),
		BearerToken:        os.Getenv("BEARER_TOKEN"),
		CrawlUsername:      os.Getenv("CRAWL_USERNAME"),
		SubscriptionType:   os.Getenv("SUBSCRIPTION_TYPE"),
		IntervalBasic:      toInt("INTERVAL_BASIC"),
		IntervalPro:        toInt("INTERVAL_PRO"),
		IntervalEnterprise: toInt("INTERVAL_ENTERPRISE"),
	}
}

func toInt(key string) int {
	val, _ := strconv.Atoi(os.Getenv(key))
	return val
}
