package send

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMattermostBotRegisteredAndSend(t *testing.T) {
	factory, ok := registered["mattermostBot"]
	if !ok || factory == nil {
		t.Fatalf("mattermostBot sender is not registered")
	}

	var gotPayload map[string]any
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("failed to decode request body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	s := factory(map[string]string{
		"type":     "mattermostBot",
		"name":     "localMM",
		"url":      srv.URL + "/hooks/abc123",
		"channel":  "ops-alerts",
		"username": "messenger-bot",
	})

	msg := &message{
		Sender:  "localMM",
		MsgType: simpleMarkdown,
		Title:   "Alert",
		Content: "**CPU** > 90%",
		Simple:  true,
		Ats:     []string{"alice", "@all"},
	}
	if err := s.send(msg); err != nil {
		t.Fatalf("mattermostBot.send returned error: %v", err)
	}
	if gotPath != "/hooks/abc123" {
		t.Fatalf("path = %q, want /hooks/abc123", gotPath)
	}
	if gotPayload["channel"] != "ops-alerts" {
		t.Fatalf("channel = %v, want ops-alerts", gotPayload["channel"])
	}
	if gotPayload["username"] != "messenger-bot" {
		t.Fatalf("username = %v, want messenger-bot", gotPayload["username"])
	}
	text, _ := gotPayload["text"].(string)
	wantText := "#### Alert\n**CPU** > 90%\n@alice @all"
	if text != wantText {
		t.Fatalf("text = %q, want %q", text, wantText)
	}
}

func TestMattermostBotNonOKResponseReturnsError(t *testing.T) {
	factory, ok := registered["mattermostBot"]
	if !ok || factory == nil {
		t.Fatalf("mattermostBot sender is not registered")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"id":"web.incoming_webhook.channel.app_error","message":"Couldn't find the channel.","status_code":400}`))
	}))
	defer srv.Close()

	s := factory(map[string]string{
		"type": "mattermostBot",
		"name": "localMM",
		"url":  srv.URL + "/hooks/bad",
	})
	err := s.send(&message{
		Sender:  "localMM",
		MsgType: simpleText,
		Content: "hello",
		Simple:  true,
	})
	if err == nil {
		t.Fatalf("expected error on HTTP 400 response, got nil")
	}
}
