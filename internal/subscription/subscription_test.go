package subscription

import (
	"testing"
	"twitter-bot-v1/internal/config"
)

func TestResolveInterval(t *testing.T) {

	cfg := &config.Config{
		SubscriptionType:   "enterprise",
		IntervalBasic:      60,
		IntervalPro:        15,
		IntervalEnterprise: 5,
	}

	interval := ResolveInterval(cfg)

	if interval != 5 {
		t.Errorf("expected 5, got %d", interval)
	}
}

func TestResolveIntervalPro(t *testing.T) {

	cfg := &config.Config{
		SubscriptionType:   "pro",
		IntervalBasic:      60,
		IntervalPro:        15,
		IntervalEnterprise: 5,
	}

	interval := ResolveInterval(cfg)

	if interval != 15 {
		t.Errorf("expected 15, got %d", interval)
	}
}

func TestResolveIntervalDefault(t *testing.T) {

	cfg := &config.Config{
		SubscriptionType:   "unknown",
		IntervalBasic:      60,
		IntervalPro:        15,
		IntervalEnterprise: 5,
	}

	interval := ResolveInterval(cfg)

	if interval != 60 {
		t.Errorf("expected 60, got %d", interval)
	}
}
