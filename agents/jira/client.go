package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type jiraClient struct {
	baseURL string
	email   string
	token   string
	http    *http.Client
}

type jiraIssue struct {
	Key     string
	Summary string
	Status  string
	Updated string
}

func newJiraClient(baseURL, email, token string) *jiraClient {
	return &jiraClient{baseURL: baseURL, email: email, token: token, http: &http.Client{}}
}

func (c *jiraClient) listIssues(jql string) ([]jiraIssue, error) {
	endpoint := fmt.Sprintf("%s/rest/api/3/search?jql=%s&fields=summary,status,updated",
		c.baseURL, url.QueryEscape(jql))
	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	req.SetBasicAuth(c.email, c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jira search: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Issues []struct {
			Key    string `json:"key"`
			Fields struct {
				Summary string `json:"summary"`
				Status  struct {
					Name string `json:"name"`
				} `json:"status"`
				Updated string `json:"updated"`
			} `json:"fields"`
		} `json:"issues"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("jira decode: %w", err)
	}

	issues := make([]jiraIssue, len(result.Issues))
	for i, raw := range result.Issues {
		issues[i] = jiraIssue{
			Key:     raw.Key,
			Summary: raw.Fields.Summary,
			Status:  raw.Fields.Status.Name,
			Updated: raw.Fields.Updated,
		}
	}
	return issues, nil
}

func (c *jiraClient) listIssuesSince(assignee, since, until string) ([]jiraIssue, error) {
	jql := fmt.Sprintf(
		`assignee = currentUser() AND updated >= "%s" AND updated <= "%s" ORDER BY updated DESC`,
		since, until,
	)
	return c.listIssues(jql)
}

func (c *jiraClient) listEpicsForInitiative(initiativeKey string) ([]jiraIssue, error) {
	jql := fmt.Sprintf("issueType = Epic AND parent = %s", initiativeKey)
	return c.listIssues(jql)
}

func (c *jiraClient) listIssuesForEpics(epicKeys []string) ([]jiraIssue, error) {
	if len(epicKeys) == 0 {
		return nil, nil
	}
	jql := fmt.Sprintf("\"Epic Link\" in (%s) AND updated >= -7d ORDER BY updated DESC",
		strings.Join(epicKeys, ","))
	return c.listIssues(jql)
}
