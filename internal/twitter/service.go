package twitter

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type UserResponse struct {
	Data struct {
		ID string `json:"id"`
	} `json:"data"`
}

type MentionResponse struct {
	Data []struct {
		ID            string `json:"id"`
		Text          string `json:"text"`
		CreatedAt     string `json:"created_at"`
		AuthorID      string `json:"author_id"`
		PublicMetrics struct {
			LikeCount    int `json:"like_count"`
			ReplyCount   int `json:"reply_count"`
			RetweetCount int `json:"retweet_count"`
			QuoteCount   int `json:"quote_count"`
		} `json:"public_metrics"`
	} `json:"data"`

	Includes struct {
		Users []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Username string `json:"username"`
		} `json:"users"`
	} `json:"includes"`

	Meta struct {
		NewestID string `json:"newest_id"`
	} `json:"meta"`
}

func (c *Client) GetUserID(username string) (string, error) {

	url := fmt.Sprintf("https://api.twitter.com/2/users/by/username/%s", username)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result UserResponse
	json.NewDecoder(resp.Body).Decode(&result)

	return result.Data.ID, nil
}

func (c *Client) GetIncomingMentions(userID string, sinceID string) (*MentionResponse, error) {

	// url := fmt.Sprintf("https://api.twitter.com/2/users/%s/mentions?max_results=10", userID)
	// url := fmt.Sprintf(
	// 	"https://api.twitter.com/2/users/%s/mentions?max_results=10&tweet.fields=created_at",
	// 	userID,
	// )
	url := fmt.Sprintf(
		"https://api.twitter.com/2/users/%s/mentions?max_results=10&tweet.fields=created_at,author_id,public_metrics&expansions=author_id&user.fields=username,name",
		userID,
	)

	if sinceID != "" {
		url += "&since_id=" + sinceID
	}

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result MentionResponse
	json.NewDecoder(resp.Body).Decode(&result)

	return &result, nil
}
