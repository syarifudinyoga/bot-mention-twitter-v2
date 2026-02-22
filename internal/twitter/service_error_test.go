package twitter

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetUserID_Error(t *testing.T) {

	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer mockServer.Close()

	client := &Client{
		BearerToken: "dummy",
		BaseURL:     mockServer.URL,
		HTTPClient:  mockServer.Client(),
	}

	_, err := client.GetUserID("test")

	if err == nil {
		t.Error("expected error but got nil")
	}
}
