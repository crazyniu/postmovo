package commands

import (
	"strings"
	"testing"
)

func TestDiscordEventRejectsExplicitTimesThatResolveToNothing(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /accounts/acc-1/discord/events":      `{"id":"e-1","name":"Party","starts_at":"2030-01-02T10:00:00Z"}`,
		"PATCH /accounts/acc-1/discord/events/e-1": `{"id":"e-1","name":"Party","starts_at":"2030-01-02T10:00:00Z"}`,
	})
	tests := []struct {
		flag string
		args []string
	}{
		{"--start", []string{"discord", "event", "update", "news", "e-1", "--start", "draft", "--description", "Updated"}},
		{"--end", []string{"discord", "event", "update", "news", "e-1", "--end", "", "--description", "Updated"}},
		{"--start", []string{"discord", "event", "create", "news", "Party", "--start", "draft", "--channel", "9"}},
	}
	for _, tt := range tests {
		before := len(server.writes)
		_, err := server.run(t, tt.args...)
		if err == nil || !strings.Contains(err.Error(), tt.flag) {
			t.Errorf("%v: expected explicit time error, got %v", tt.args, err)
		}
		if len(server.writes) != before {
			t.Errorf("%v sent a mutation despite invalid time: %+v", tt.args, server.writes[before:])
		}
	}
	if _, err := server.run(t, "discord", "event", "update", "news", "e-1", "--description", "Updated"); err != nil {
		t.Fatal(err)
	}
	if body := server.writes[len(server.writes)-1].body; len(body) != 1 || body["description"] != "Updated" {
		t.Fatalf("omitted times changed update: %v", body)
	}
	if _, err := server.run(t, "discord", "event", "create", "news", "Party", "--start", "2030-01-02T10:00:00Z", "--channel", "9"); err != nil {
		t.Fatal(err)
	}
	if body := server.writes[len(server.writes)-1].body; body["starts_at"] != "2030-01-02T10:00:00Z" || body["channel_id"] != "9" || body["ends_at"] != nil {
		t.Fatalf("optional end altered create: %v", body)
	}
}
