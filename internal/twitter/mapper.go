package twitter

import (
	"time"
	"twitter-bot-v1/internal/storage"
)

func MapMentionToIncoming(
	m MentionResponseData,
	users []MentionUser,
	subscription string,
) storage.IncomingData {

	var authorName, authorUsername string

	for _, u := range users {
		if u.ID == m.AuthorID {
			authorName = u.Name
			authorUsername = u.Username
			break
		}
	}

	createdUTC := m.CreatedAt
	createdTime, _ := time.Parse(time.RFC3339, m.CreatedAt)

	return storage.IncomingData{
		ID:               m.ID,
		Text:             m.Text,
		AuthorID:         m.AuthorID,
		AuthorName:       authorName,
		AuthorUsername:   authorUsername,
		LikeCount:        m.PublicMetrics.LikeCount,
		ReplyCount:       m.PublicMetrics.ReplyCount,
		RetweetCount:     m.PublicMetrics.RetweetCount,
		QuoteCount:       m.PublicMetrics.QuoteCount,
		CreatedAtUTC:     createdUTC,
		CreatedAtWIB:     createdTime.Add(7 * time.Hour).Format("2006-01-02 15:04:05"),
		CrawledAt:        time.Now().Format("2006-01-02 15:04:05"),
		DelaySeconds:     int64(time.Since(createdTime).Round(time.Second).Seconds()),
		SubscriptionType: subscription,
	}
}
