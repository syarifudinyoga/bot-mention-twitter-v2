package twitter

import (
	"testing"
)

func TestMapMentionToIncoming(t *testing.T) {

	m := MentionResponseData{
		ID:        "1",
		Text:      "hello",
		CreatedAt: "2026-02-21T05:10:00Z",
		AuthorID:  "99",
	}

	m.PublicMetrics.LikeCount = 10

	users := []MentionUser{
		{
			ID:       "99",
			Name:     "Budi",
			Username: "budi123",
		},
	}

	result := MapMentionToIncoming(m, users, "pro")

	if result.AuthorUsername != "budi123" {
		t.Errorf("expected budi123, got %s", result.AuthorUsername)
	}
}
