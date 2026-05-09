package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type slackClient struct {
	token   string
	baseURL string
	http    *http.Client
}

func newSlackClient(token, baseURL string) *slackClient {
	if baseURL == "" {
		baseURL = "https://slack.com"
	}
	return &slackClient{token: token, baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *slackClient) postMessage(channel, text string) error {
	body, _ := json.Marshal(map[string]string{"channel": channel, "text": text})
	req, _ := http.NewRequest(http.MethodPost, c.baseURL+"/api/chat.postMessage", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("slack post: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("slack decode: %w", err)
	}
	if !result.OK {
		return fmt.Errorf("slack API error: %s", result.Error)
	}
	return nil
}
