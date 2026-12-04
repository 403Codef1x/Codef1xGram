// Package api — JSON-фасад ядра. Клиент вызывает Call(method, payload) и
// получает JSON-совместимый результат. Граница специально тонкая: новая
// функция добавляется одним методом, без изменения биндингов.
package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/codef1x/Codef1xGram/core/link"
	"github.com/codef1x/Codef1xGram/core/model"
	"github.com/codef1x/Codef1xGram/core/probe"
	"github.com/codef1x/Codef1xGram/core/settings"
	"github.com/codef1x/Codef1xGram/core/store"
)

// Version — версия ядра, не версия клиента.
const Version = "0.1.0"

// API связывает фасад с хранилищем.
type API struct {
	store *store.Store
}

// New создаёт фасад поверх хранилища.
func New(st *store.Store) *API {
	return &API{store: st}
}

// Call выполняет метод. payload может быть nil.
func (a *API) Call(method string, payload json.RawMessage) (any, error) {
	switch method {
	case "state.get":
		return a.store.Snapshot(), nil

	case "settings.menu":
		return settings.Menu(), nil
	case "settings.set":
		return a.settingsSet(payload)

	case "server.list":
		return a.store.Snapshot().Servers, nil
	case "server.add":
		return a.serverAdd(payload)
	case "server.select":
		return a.serverSelect(payload)
	case "server.remove":
		return a.serverRemove(payload)
	case "server.ping":
		return a.serverPing(payload)

	case "subscription.list":
		return a.store.Snapshot().Subscriptions, nil
	case "subscription.add":
		return a.subscriptionAdd(payload)
	case "subscription.remove":
		return a.subscriptionRemove(payload)

	case "hwid.get":
		return map[string]string{"hwid": a.store.Snapshot().HWID}, nil
	case "hwid.reset":
		return a.hwidReset()

	case "about":
		return map[string]string{
			"name":    "Codef1xGram",
			"version": Version,
			"core":    "codef1xlink",
		}, nil

	default:
		return nil, fmt.Errorf("unknown method %q", method)
	}
}

func (a *API) settingsSet(payload json.RawMessage) (any, error) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	row, ok := menuRow(req.Key)
	if !ok {
		return nil, fmt.Errorf("unknown setting %q", req.Key)
	}

	switch row.Widget {
	case settings.WidgetToggle:
		if req.Value != "0" && req.Value != "1" {
			return nil, fmt.Errorf("setting %q expects 0 or 1", req.Key)
		}
	case settings.WidgetChoice:
		valid := false
		for _, option := range row.Options {
			if option.Value == req.Value {
				valid = true
				break
			}
		}
		if !valid {
			return nil, fmt.Errorf("setting %q has no option %q", req.Key, req.Value)
		}
	default:
		return nil, fmt.Errorf("setting %q is read-only", req.Key)
	}

	err := a.store.Update(func(state *model.State) error {
		state.Settings[req.Key] = req.Value
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]string{"key": req.Key, "value": req.Value}, nil
}

func (a *API) serverAdd(payload json.RawMessage) (any, error) {
	var req struct {
		Link string `json:"link"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	server, err := link.Parse(req.Link)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		server.Name = req.Name
	}
	server.ID = newID()

	err = a.store.Update(func(state *model.State) error {
		state.Servers = append(state.Servers, server)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return server, nil
}

func (a *API) serverSelect(payload json.RawMessage) (any, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	err := a.store.Update(func(state *model.State) error {
		for _, server := range state.Servers {
			if server.ID == req.ID {
				state.SelectedServerID = req.ID
				return nil
			}
		}
		return fmt.Errorf("server %q not found", req.ID)
	})
	if err != nil {
		return nil, err
	}
	return map[string]string{"selected": req.ID}, nil
}

func (a *API) serverRemove(payload json.RawMessage) (any, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	err := a.store.Update(func(state *model.State) error {
		next := state.Servers[:0]
		found := false
		for _, server := range state.Servers {
			if server.ID == req.ID {
				found = true
				continue
			}
			next = append(next, server)
		}
		if !found {
			return fmt.Errorf("server %q not found", req.ID)
		}
		state.Servers = next
		if state.SelectedServerID == req.ID {
			state.SelectedServerID = ""
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]bool{"removed": true}, nil
}

func (a *API) serverPing(payload json.RawMessage) (any, error) {
	var req struct {
		ID        string `json:"id"`
		TimeoutMS int    `json:"timeout_ms"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	snapshot := a.store.Snapshot()
	var target *model.Server
	for i := range snapshot.Servers {
		if snapshot.Servers[i].ID == req.ID {
			target = &snapshot.Servers[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("server %q not found", req.ID)
	}

	timeout := time.Duration(req.TimeoutMS) * time.Millisecond
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	latency, err := probe.TCP(ctx, target.Address, target.Port, timeout)
	if err != nil {
		return map[string]any{"id": req.ID, "ok": false, "error": err.Error()}, nil
	}

	err = a.store.Update(func(state *model.State) error {
		for i := range state.Servers {
			if state.Servers[i].ID == req.ID {
				state.Servers[i].LastPingMS = latency
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return map[string]any{"id": req.ID, "ok": true, "latency_ms": latency}, nil
}

func (a *API) subscriptionAdd(payload json.RawMessage) (any, error) {
	var req struct {
		URL  string `json:"url"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	req.URL = strings.TrimSpace(req.URL)
	parsed, err := url.Parse(req.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("subscription URL must be http(s)")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = parsed.Host
	}

	sub := model.Subscription{
		ID:        newID(),
		Name:      name,
		URL:       req.URL,
		UpdatedAt: time.Now().UTC(),
	}

	err = a.store.Update(func(state *model.State) error {
		state.Subscriptions = append(state.Subscriptions, sub)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sub, nil
}

func (a *API) subscriptionRemove(payload json.RawMessage) (any, error) {
	var req struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(payload, &req); err != nil {
		return nil, err
	}

	err := a.store.Update(func(state *model.State) error {
		found := false
		subs := state.Subscriptions[:0]
		for _, sub := range state.Subscriptions {
			if sub.ID == req.ID {
				found = true
				continue
			}
			subs = append(subs, sub)
		}
		if !found {
			return fmt.Errorf("subscription %q not found", req.ID)
		}
		state.Subscriptions = subs

		servers := state.Servers[:0]
		for _, server := range state.Servers {
			if server.SubscriptionID == req.ID {
				continue
			}
			servers = append(servers, server)
		}
		state.Servers = servers
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]bool{"removed": true}, nil
}

func (a *API) hwidReset() (any, error) {
	hwid := newID()
	err := a.store.Update(func(state *model.State) error {
		state.HWID = hwid
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]string{"hwid": hwid}, nil
}

func menuRow(key string) (settings.Row, bool) {
	for _, section := range settings.Menu() {
		for _, row := range section.Rows {
			if row.Key == key {
				return row, true
			}
		}
	}
	return settings.Row{}, false
}

func newID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}
