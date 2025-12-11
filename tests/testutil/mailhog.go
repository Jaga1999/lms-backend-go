package testutil

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// MailhogMessage represents a message from Mailhog API
type MailhogMessage struct {
	ID   string `json:"ID"`
	From struct {
		Mailbox string `json:"Mailbox"`
		Domain  string `json:"Domain"`
	} `json:"From"`
	To []struct {
		Mailbox string `json:"Mailbox"`
		Domain  string `json:"Domain"`
	} `json:"To"`
	Content struct {
		Headers map[string][]string `json:"Headers"`
		Body    string              `json:"Body"`
	} `json:"Content"`
	Subject string // Computed property
}

// MailhogResponse represents list of messages
type MailhogResponse struct {
	Total int              `json:"total"`
	Count int              `json:"count"`
	Start int              `json:"start"`
	Items []MailhogMessage `json:"items"`
}

// GetMailhogMessages fetches emails from Mailhog
func GetMailhogMessages() ([]MailhogMessage, error) {
	resp, err := http.Get("http://localhost:8026/api/v2/messages")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mailhog returned status: %d", resp.StatusCode)
	}

	var mhResp MailhogResponse
	if err := json.NewDecoder(resp.Body).Decode(&mhResp); err != nil {
		return nil, err
	}

	// Normalize subject for convenience
	for i := range mhResp.Items {
		if sub, ok := mhResp.Items[i].Content.Headers["Subject"]; ok && len(sub) > 0 {
			mhResp.Items[i].Subject = sub[0]
		}
	}

	return mhResp.Items, nil
}

// ClearMailhog deletes all messages
func ClearMailhog() error {
	req, err := http.NewRequest("DELETE", "http://localhost:8026/api/v1/messages", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// WaitForEmail waits for an email to appear. Returns list of messages or error.
func WaitForEmail(timeout time.Duration, minCount int) ([]MailhogMessage, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		msgs, err := GetMailhogMessages()
		if err == nil && len(msgs) >= minCount {
			return msgs, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, fmt.Errorf("timeout waiting for %d emails", minCount)
}
