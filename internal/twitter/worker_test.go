package twitter

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProcessOnce(t *testing.T) {

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if strings.Contains(r.URL.Path, "/users/by/username/") {
			w.Write([]byte(`{
				"data": { "id": "123" }
			}`))
			return
		}

		w.Write([]byte(`{
			"data": [],
			"meta": { "newest_id": "1" }
		}`))
	}))
	defer mockServer.Close()

	client := &Client{
		BearerToken: "dummy",
		BaseURL:     mockServer.URL,
		HTTPClient:  mockServer.Client(),
	}

	err := client.ProcessOnce("test", "pro")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
