package api

import (
	"encoding/json"
	"testing"

	"github.com/codef1x/Codef1xGram/core/model"
	"github.com/codef1x/Codef1xGram/core/settings"
	"github.com/codef1x/Codef1xGram/core/store"
)

func newTestAPI(t *testing.T) *API {
	t.Helper()
	st, err := store.Open(t.TempDir() + "/codef1x.json")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return New(st)
}

func TestMenuIsRenderable(t *testing.T) {
	a := newTestAPI(t)

	result, err := a.Call("settings.menu", nil)
	if err != nil {
		t.Fatalf("settings.menu: %v", err)
	}

	sections, ok := result.([]settings.Section)
	if !ok {
		t.Fatalf("unexpected menu type %T", result)
	}
	if len(sections) == 0 {
		t.Fatal("menu is empty")
	}

	seen := map[string]bool{}
	for _, section := range sections {
		if section.Key == "" || section.TitleKey == "" {
			t.Fatalf("section without key or title: %+v", section)
		}
		for _, row := range section.Rows {
			if row.Key == "" || row.TitleKey == "" {
				t.Fatalf("row without key or title: %+v", row)
			}
			if seen[row.Key] {
				t.Fatalf("duplicate row key %q", row.Key)
			}
			seen[row.Key] = true
		}
	}
}

func TestSettingsSetValidatesValue(t *testing.T) {
	a := newTestAPI(t)

	payload := json.RawMessage(`{"key":"appearance.theme","value":"dark"}`)
	if _, err := a.Call("settings.set", payload); err != nil {
		t.Fatalf("settings.set: %v", err)
	}

	state := a.store.Snapshot()
	if state.Settings["appearance.theme"] != "dark" {
		t.Fatalf("theme was not saved: %+v", state.Settings)
	}

	bad := json.RawMessage(`{"key":"appearance.theme","value":"neon"}`)
	if _, err := a.Call("settings.set", bad); err == nil {
		t.Fatal("expected validation error for unknown option")
	}
}

func TestServerAddAndSelect(t *testing.T) {
	a := newTestAPI(t)

	added, err := a.Call("server.add", json.RawMessage(`{"link":"vless://uuid@example.com:443#Test"}`))
	if err != nil {
		t.Fatalf("server.add: %v", err)
	}
	server, ok := added.(model.Server)
	if !ok {
		t.Fatalf("unexpected server type %T", added)
	}
	if server.Address != "example.com" || server.Port != 443 || server.Name != "Test" {
		t.Fatalf("unexpected server: %+v", server)
	}

	if _, err := a.Call("server.select", json.RawMessage(`{"id":"`+server.ID+`"}`)); err != nil {
		t.Fatalf("server.select: %v", err)
	}
	if got := a.store.Snapshot().SelectedServerID; got != server.ID {
		t.Fatalf("selected = %q, want %q", got, server.ID)
	}
}

func TestSubscriptionAddValidatesURL(t *testing.T) {
	a := newTestAPI(t)

	if _, err := a.Call("subscription.add", json.RawMessage(`{"url":"ftp://example.com/sub"}`)); err == nil {
		t.Fatal("expected error for non-http URL")
	}

	if _, err := a.Call("subscription.add", json.RawMessage(`{"url":"https://example.com/sub"}`)); err != nil {
		t.Fatalf("subscription.add: %v", err)
	}
	if got := len(a.store.Snapshot().Subscriptions); got != 1 {
		t.Fatalf("subscriptions = %d, want 1", got)
	}
}
