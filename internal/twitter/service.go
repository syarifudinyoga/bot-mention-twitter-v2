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

// type MentionResponse struct {
// 	Data []struct {
// 		ID            string `json:"id"`
// 		Text          string `json:"text"`
// 		CreatedAt     string `json:"created_at"`
// 		AuthorID      string `json:"author_id"`
// 		PublicMetrics struct {
// 			LikeCount    int `json:"like_count"`
// 			ReplyCount   int `json:"reply_count"`
// 			RetweetCount int `json:"retweet_count"`
// 			QuoteCount   int `json:"quote_count"`
// 		} `json:"public_metrics"`
// 	} `json:"data"`

// 	Includes struct {
// 		Users []struct {
// 			ID       string `json:"id"`
// 			Name     string `json:"name"`
// 			Username string `json:"username"`
// 		} `json:"users"`
// 	} `json:"includes"`

// 	Meta struct {
// 		NewestID string `json:"newest_id"`
// 	} `json:"meta"`
// }

// type MentionResponse struct {
// 	Data []MentionResponseData `json:"data"`

// 	Includes struct {
// 		Users []MentionUser `json:"users"`
// 	} `json:"includes"`

// 	Meta struct {
// 		NewestID string `json:"newest_id"`
// 	} `json:"meta"`
// }

// type MentionResponseData struct {
// 	ID            string `json:"id"`
// 	Text          string `json:"text"`
// 	CreatedAt     string `json:"created_at"`
// 	AuthorID      string `json:"author_id"`
// 	PublicMetrics struct {
// 		LikeCount    int `json:"like_count"`
// 		ReplyCount   int `json:"reply_count"`
// 		RetweetCount int `json:"retweet_count"`
// 		QuoteCount   int `json:"quote_count"`
// 	} `json:"public_metrics"`
// }

// type MentionUser struct {
// 	ID       string `json:"id"`
// 	Name     string `json:"name"`
// 	Username string `json:"username"`
// }

type MentionResponse struct {
	Data []MentionResponseData `json:"data"`

	Includes struct {
		Users []MentionUser `json:"users"`
	} `json:"includes"`

	Meta struct {
		NewestID string `json:"newest_id"`
	} `json:"meta"`
}

type MentionResponseData struct {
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
}

type MentionUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

func (c *Client) GetUserID(username string) (string, error) {

	// url := fmt.Sprintf("https://api.twitter.com/2/users/by/username/%s", username)
	url := fmt.Sprintf("%s/2/users/by/username/%s", c.BaseURL, username)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)

	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{}
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.Data.ID, nil
}

func (c *Client) GetIncomingMentions(userID string) (*MentionResponse, error) {

	url := fmt.Sprintf(
		"%s/2/users/%s/mentions?max_results=10&tweet.fields=created_at,author_id,public_metrics&expansions=author_id&user.fields=username,name",
		c.BaseURL,
		userID,
	)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.BearerToken)

	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{}
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result MentionResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
