package subscription

import "twitter-bot-v1/internal/config"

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
