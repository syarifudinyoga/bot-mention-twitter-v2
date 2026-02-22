package twitter

import (
	// "fmt"
	"fmt"
	"time"
)

// func (c *Client) StartIncomingWorker(username string, interval int) {

// 	go func() {

// 		userID, err := c.GetUserID(username)
// 		if err != nil {
// 			fmt.Println("Error get user:", err)
// 			return
// 		}

// 		fmt.Println("Monitoring mentions for:", username)

// 		for {

// 			lastID := storage.GetLastID()

// 			result, err := c.GetIncomingMentions(userID, lastID)
// 			if err != nil {
// 				fmt.Println("Error get mentions:", err)
// 				time.Sleep(time.Duration(interval) * time.Second)
// 				continue
// 			}

// 			if len(result.Data) > 0 {

// 				fmt.Println("=== NEW INCOMING ===")

// 				var toSave []storage.IncomingData

// 				loc, _ := time.LoadLocation("Asia/Jakarta")

// 				for _, m := range result.Data {

// 					createdTime, _ := time.Parse(time.RFC3339, m.CreatedAt)
// 					createdWIB := createdTime.In(loc)
// 					now := time.Now()
// 					delay := now.Sub(createdTime).Seconds()

// 					// cari author info
// 					var authorName, authorUsername string
// 					for _, u := range result.Includes.Users {
// 						if u.ID == m.AuthorID {
// 							authorName = u.Name
// 							authorUsername = u.Username
// 							break
// 						}
// 					}

// 					toSave = append(toSave, storage.IncomingData{
// 						ID:   m.ID,
// 						Text: m.Text,

// 						AuthorID:   m.AuthorID,
// 						AuthorName: authorName,
// 						AuthorUser: authorUsername,

// 						LikeCount:    m.PublicMetrics.LikeCount,
// 						ReplyCount:   m.PublicMetrics.ReplyCount,
// 						RetweetCount: m.PublicMetrics.RetweetCount,
// 						QuoteCount:   m.PublicMetrics.QuoteCount,

// 						CreatedAtUTC: m.CreatedAt,
// 						CreatedAtWIB: createdWIB.Format("2006-01-02 15:04:05"),
// 						CrawledAt:    now.Format("2006-01-02 15:04:05"),
// 						DelaySeconds: int64(delay),

// 						// Subscription: cfg.SubscriptionType,
// 					})
// 				}

// 				storage.SaveIncomingToJSON(toSave)
// 				storage.SetLastID(result.Meta.NewestID)
// 			}

// 			time.Sleep(time.Duration(interval) * time.Second)
// 		}
// 	}()
// }

// func (c *Client) ProcessOnce(username string, subscription string) error {

// 	userID, err := c.GetUserID(username)
// 	if err != nil {
// 		return err
// 	}

// 	// result, err := c.GetIncomingMentions(userID, "")
// 	lastID := storage.GetLastID()

// 	result, err := c.GetIncomingMentions(userID, lastID)
// 	if err != nil {
// 		return err
// 	}

// 	if len(result.Data) == 0 {
// 		return nil
// 	}

// 	var toSave []storage.IncomingData

// 	for _, m := range result.Data {

// 		// mapped := MapMentionToIncoming(
// 		// 	m,
// 		// 	result.Includes.Users,
// 		// 	subscription,
// 		// )
// 		mapped := MapMentionToIncoming(
// 			m,
// 			result.Includes.Users,
// 			subscription,
// 		)

// 		toSave = append(toSave, mapped)
// 	}

// 	storage.SetLastID(result.Meta.NewestID)

// 	return storage.SaveIncomingToJSON(toSave)
// }

func (c *Client) ProcessOnce(username string, subscription string) error {

	fmt.Println("=== CHECK 10 LAST MENTIONS ===")

	userID, err := c.GetUserID(username)
	if err != nil {
		return err
	}

	result, err := c.GetIncomingMentions(userID)
	if err != nil {
		return err
	}

	fmt.Println("Mentions found:", len(result.Data))

	for _, m := range result.Data {

		fmt.Println("----")
		fmt.Println("ID:", m.ID)
		fmt.Println("Text:", m.Text)
		fmt.Println("Created:", m.CreatedAt)
		fmt.Println("AuthorID:", m.AuthorID)
		fmt.Println("Likes:", m.PublicMetrics.LikeCount)
		fmt.Println("Replies:", m.PublicMetrics.ReplyCount)
		fmt.Println("Retweets:", m.PublicMetrics.RetweetCount)
		fmt.Println("----")
	}

	return nil
}

func (c *Client) StartIncomingWorker(username string, interval int, subscription string) {

	go func() {
		for {
			_ = c.ProcessOnce(username, subscription)
			time.Sleep(time.Duration(interval) * time.Second)
		}
	}()
}
