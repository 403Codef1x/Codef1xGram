// Package model содержит типы состояния Codef1xGram.
package model

import "time"

// Protocol — протокол сервера Codef1xLink.
type Protocol string

const (
	ProtocolVLESS       Protocol = "vless"
	ProtocolVMess       Protocol = "vmess"
	ProtocolTrojan      Protocol = "trojan"
	ProtocolShadowsocks Protocol = "shadowsocks"
	ProtocolCustom      Protocol = "custom"
)

// Server — один сервер туннеля.
type Server struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Protocol       Protocol `json:"protocol"`
	Address        string   `json:"address"`
	Port           int      `json:"port"`
	SubscriptionID string   `json:"subscription_id,omitempty"`
	// Raw хранит исходную ссылку или полный конфиг провайдера.
	Raw        string `json:"raw,omitempty"`
	LastPingMS int    `json:"last_ping_ms,omitempty"`
}

// Subscription — источник серверов.
type Subscription struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	UpdatedAt time.Time `json:"updated_at"`
}

// State — всё состояние приложения. Хранится одним JSON-файлом.
type State struct {
	Version          int               `json:"version"`
	Servers          []Server          `json:"servers"`
	Subscriptions    []Subscription    `json:"subscriptions"`
	SelectedServerID string            `json:"selected_server_id,omitempty"`
	Settings         map[string]string `json:"settings,omitempty"`
	HWID             string            `json:"hwid"`
}

// NewState возвращает пустое состояние с заполненными коллекциями.
func NewState() State {
	return State{
		Version:       1,
		Servers:       []Server{},
		Subscriptions: []Subscription{},
		Settings:      map[string]string{},
	}
}
