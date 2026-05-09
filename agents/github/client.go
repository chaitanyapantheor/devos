package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ghClient struct {
	token   string
	baseURL string
	http    *http.Client
}

type pullRequest struct {
	Number  int
	Title   string
	State   string
	URL     string
	Updated string
}

func newGitHubClient(token, baseURL string) *ghClient {
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	return &ghClient{token: token, baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *ghClient) listMyPRs(window string) ([]pullRequest, error) {
	since, err := windowToISO(window)
	if err != nil {
		return nil, err
	}
	q := url.QueryEscape(fmt.Sprintf("type:pr author:@me updated:>%s", since))
	endpoint := fmt.Sprintf("%s/search/issues?q=%s&sort=updated&order=desc&per_page=20", c.baseURL, q)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("github new request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github API error: status %d", resp.StatusCode)
	}

	var result struct {
		Items []struct {
			Number  int    `json:"number"`
			Title   string `json:"title"`
			State   string `json:"state"`
			HTMLURL string `json:"html_url"`
			Updated string `json:"updated_at"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("github decode: %w", err)
	}

	prs := make([]pullRequest, len(result.Items))
	for i, raw := range result.Items {
		prs[i] = pullRequest{
			Number:  raw.Number,
			Title:   raw.Title,
			State:   raw.State,
			URL:     raw.HTMLURL,
			Updated: raw.Updated,
		}
	}
	return prs, nil
}

func windowToISO(window string) (string, error) {
	var d time.Duration
	switch window {
	case "24h":
		d = 24 * time.Hour
	case "7d":
		d = 7 * 24 * time.Hour
	default:
		return "", fmt.Errorf("unsupported window %q: use '24h' or '7d'", window)
	}
	return time.Now().Add(-d).Format("2006-01-02"), nil
}
