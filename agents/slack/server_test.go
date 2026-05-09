package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlackClient_PostMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/chat.postMessage", r.URL.Path)
		assert.Equal(t, "Bearer xoxb-token", r.Header.Get("Authorization"))
		var payload map[string]string
		json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "#standup", payload["channel"])
		assert.Equal(t, "Hello standup!", payload["text"])
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"ts":"1234567890.123456"}`))
	}))
	defer srv.Close()

	c := newSlackClient("xoxb-token", srv.URL)
	err := c.postMessage("#standup", "Hello standup!")
	require.NoError(t, err)
}

func TestSlackClient_PostMessage_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
	}))
	defer srv.Close()

	c := newSlackClient("xoxb-token", srv.URL)
	err := c.postMessage("#bad-channel", "test")
	assert.ErrorContains(t, err, "channel_not_found")
}
