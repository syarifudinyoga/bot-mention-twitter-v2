package subscription

import (
	// "testing"
	"twitter-bot-v1/internal/config"
)

func ResolveInterval(cfg *config.Config) int {

	switch cfg.SubscriptionType {
	case "enterprise":
		return cfg.IntervalEnterprise
	case "pro":
		return cfg.IntervalPro
	default:
		return cfg.IntervalBasic
	}
}

// func TestResolveInterval(t *testing.T) {

// 	cfg := &config.Config{
// 		SubscriptionType:   "pro",
// 		IntervalBasic:      60,
// 		IntervalPro:        15,
// 		IntervalEnterprise: 5,
// 	}

// 	interval := ResolveInterval(cfg)

// 	if interval != 15 {
// 		t.Errorf("expected 15, got %d", interval)
// 	}
// }
