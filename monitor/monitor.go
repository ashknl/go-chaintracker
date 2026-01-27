package monitor

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type Action struct {
	Timestamp string `json:"created_at"`
	From      string `json:"from"`
	To        string `json:"to"`
	Data      string `json:"data"`
	TxHash    string `json:"tx_hash"`
}

type ApiResponse struct {
	Actions []Action `json:"actions"`
}

type Update struct {
	Username string
	Data     string
	TxHash   string
	From     string
	To       string
}

func CheckForUpdates(usernames []string) ([]Update, error) {
	var updates []Update

	for _, username := range usernames {
		log.Println("checking for username ", username)
		url := fmt.Sprintf("https://www.iostscan.com/api/account/%s/actions?page=1&size=20", username)
		resp, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()

		var apiResponse ApiResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
			return nil, err
		}

		if len(apiResponse.Actions) > 0 {
			action := apiResponse.Actions[0]
			// log.Println("recieved action: ", action)
			createdAt, err := time.Parse(time.RFC3339, action.Timestamp)
			if err != nil {
				return nil, err
			}

			if time.Since(createdAt) < 5*time.Minute && action.From != username && action.Data != "" {
				updates = append(updates, Update{
					Username: username,
					Data:     action.Data,
					TxHash:   action.TxHash,
					From:     action.From,
					To:       action.To,
				})
			}
		}
	}

	return updates, nil
}
