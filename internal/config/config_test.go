package config

import (
	"os"
	"testing"
)

func TestToInt(t *testing.T) {
	os.Setenv("TEST_INT", "123")

	val := toInt("TEST_INT")

	if val != 123 {
		t.Errorf("expected 123, got %d", val)
	}
}

func TestLoad(t *testing.T) {

	os.Setenv("PORT", "8080")
	os.Setenv("BEARER_TOKEN", "abc")
	os.Setenv("CRAWL_USERNAME", "user")
	os.Setenv("SUBSCRIPTION_TYPE", "pro")
	os.Setenv("INTERVAL_BASIC", "60")
	os.Setenv("INTERVAL_PRO", "15")
	os.Setenv("INTERVAL_ENTERPRISE", "5")

	cfg := Load()

	if cfg.BearerToken != "abc" {
		t.Error("failed load bearer token")
	}

	if cfg.IntervalPro != 15 {
		t.Error("failed load interval")
	}
}
