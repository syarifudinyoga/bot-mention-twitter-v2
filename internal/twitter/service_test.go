package twitter

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserID(t *testing.T) {

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"data": {
				"id": "999999"
			}
		}`))
	}))
	defer mockServer.Close()

	client := &Client{
		BearerToken: "dummy",
		BaseURL:     mockServer.URL,
		HTTPClient:  mockServer.Client(),
	}

	userID, err := client.GetUserID("test")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if userID != "999999" {
		t.Errorf("expected 999999, got %s", userID)
	}
}
