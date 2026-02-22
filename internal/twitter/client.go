package twitter

import "net/http"

type Client struct {
	BearerToken string
	BaseURL     string
	HTTPClient  *http.Client
}
