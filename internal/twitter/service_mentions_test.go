package twitter

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetIncomingMentions(t *testing.T) {

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"data": [
				{
					"id": "1",
					"text": "hello",
					"created_at": "2026-02-21T05:10:00Z",
					"author_id": "99",
					"public_metrics": {
						"like_count": 5,
						"reply_count": 2,
						"retweet_count": 1,
						"quote_count": 0
					}
				}
			],
			"includes": {
				"users": []
			},
			"meta": {
				"newest_id": "1"
			}
		}`))
	}))
	defer mockServer.Close()

	client := &Client{
		BearerToken: "dummy",
		BaseURL:     mockServer.URL,
		HTTPClient:  mockServer.Client(),
	}

	resp, err := client.GetIncomingMentions("123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(resp.Data) != 1 {
		t.Error("expected 1 mention")
	}
}
