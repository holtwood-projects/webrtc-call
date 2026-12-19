package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestIceServersDefault(t *testing.T) {
	t.Setenv("STUN_URLS", "")
	t.Setenv("TURN_URLS", "")
	t.Setenv("TURN_USERNAME", "")
	t.Setenv("TURN_CREDENTIAL", "")

	servers := iceServersFromEnv()
	if len(servers) != 1 {
		t.Fatalf("expected only the default STUN server, got %d entries", len(servers))
	}
	if got := servers[0].URLs; len(got) != 1 || got[0] != "stun:stun.l.google.com:19302" {
		t.Fatalf("unexpected default STUN URLs: %v", got)
	}
}

func TestIceServersWithTurn(t *testing.T) {
	t.Setenv("STUN_URLS", "stun:stun.internal:3478, stun:backup.internal:3478")
	t.Setenv("TURN_URLS", "turn:turn.internal:3478?transport=udp,turn:turn.internal:3478?transport=tcp")
	t.Setenv("TURN_USERNAME", "alice")
	t.Setenv("TURN_CREDENTIAL", "secret")

	servers := iceServersFromEnv()
	if len(servers) != 2 {
		t.Fatalf("expected STUN and TURN entries, got %d", len(servers))
	}
	if got := servers[0].URLs; len(got) != 2 || got[0] != "stun:stun.internal:3478" || got[1] != "stun:backup.internal:3478" {
		t.Fatalf("unexpected STUN URLs: %v", got)
	}
	turn := servers[1]
	if len(turn.URLs) != 2 || turn.Username != "alice" || turn.Credential != "secret" {
		t.Fatalf("unexpected TURN config: %+v", turn)
	}
}

func TestWriteIceServersJSON(t *testing.T) {
	t.Setenv("STUN_URLS", "")
	t.Setenv("TURN_URLS", "turn:turn.internal:3478")
	t.Setenv("TURN_USERNAME", "alice")
	t.Setenv("TURN_CREDENTIAL", "secret")

	recorder := httptest.NewRecorder()
	writeIceServers(recorder)
	if recorder.Code != 200 {
		t.Fatalf("unexpected status: %d", recorder.Code)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("unexpected Cache-Control: %q", got)
	}

	var body struct {
		IceServers []iceServer `json:"iceServers"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.IceServers) != 2 {
		t.Fatalf("expected two ICE entries, got %d", len(body.IceServers))
	}
}
