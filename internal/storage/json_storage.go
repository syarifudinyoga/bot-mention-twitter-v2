package storage

import (
	"encoding/json"
	"os"
	// "path/filepath"
)

// type IncomingData struct {
// 	ID   string `json:"id"`
// 	Text string `json:"text"`

// 	AuthorID   string `json:"author_id"`
// 	AuthorName string `json:"author_name"`
// 	AuthorUser string `json:"author_username"`

// 	LikeCount    int `json:"like_count"`
// 	ReplyCount   int `json:"reply_count"`
// 	RetweetCount int `json:"retweet_count"`
// 	QuoteCount   int `json:"quote_count"`

// 	CreatedAtUTC string `json:"created_at_utc"`
// 	CreatedAtWIB string `json:"created_at_wib"`
// 	CrawledAt    string `json:"crawled_at"`
// 	DelaySeconds int64  `json:"delay_seconds"`

// 	Subscription string `json:"subscription_type"`
// }

type IncomingData struct {
	ID               string `json:"id"`
	Text             string `json:"text"`
	AuthorID         string `json:"author_id"`
	AuthorName       string `json:"author_name"`
	AuthorUsername   string `json:"author_username"`
	LikeCount        int    `json:"like_count"`
	ReplyCount       int    `json:"reply_count"`
	RetweetCount     int    `json:"retweet_count"`
	QuoteCount       int    `json:"quote_count"`
	CreatedAtUTC     string `json:"created_at_utc"`
	CreatedAtWIB     string `json:"created_at_wib"`
	CrawledAt        string `json:"crawled_at"`
	DelaySeconds     int64  `json:"delay_seconds"`
	SubscriptionType string `json:"subscription_type"`
}

// func SaveIncomingToJSON(newData []IncomingData) error {

// 	filePath := "data/incoming.json"

// 	// 🔥 Buat folder kalau belum ada
// 	dir := filepath.Dir(filePath)
// 	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
// 		return err
// 	}

// 	var existing []IncomingData

// 	// kalau file sudah ada → load
// 	if _, err := os.Stat(filePath); err == nil {

// 		file, err := os.ReadFile(filePath)
// 		if err != nil {
// 			return err
// 		}

// 		json.Unmarshal(file, &existing)
// 	}

// 	// append data baru
// 	existing = append(existing, newData...)

// 	// save ulang
// 	output, err := json.MarshalIndent(existing, "", "  ")
// 	if err != nil {
// 		return err
// 	}

//		return os.WriteFile(filePath, output, 0644)
//	}
func SaveIncomingToJSON(newData []IncomingData) error {

	filePath := "incoming.json"

	var existing []IncomingData

	if _, err := os.Stat(filePath); err == nil {

		file, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}

		json.Unmarshal(file, &existing)
	}

	existing = append(existing, newData...)

	output, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, output, 0644)
}
