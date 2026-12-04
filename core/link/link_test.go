package link

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/codef1x/Codef1xGram/core/model"
)

func TestParseVLESS(t *testing.T) {
	server, err := Parse("vless://uuid@example.com:443?security=reality#Мой%20сервер")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if server.Protocol != model.ProtocolVLESS {
		t.Fatalf("protocol = %q", server.Protocol)
	}
	if server.Address != "example.com" || server.Port != 443 {
		t.Fatalf("address = %s:%d", server.Address, server.Port)
	}
	if server.Name != "Мой сервер" {
		t.Fatalf("name = %q", server.Name)
	}
}

func TestParseTrojan(t *testing.T) {
	server, err := Parse("trojan://secret@example.org:8443#Trojan")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if server.Protocol != model.ProtocolTrojan || server.Port != 8443 {
		t.Fatalf("unexpected server: %+v", server)
	}
}

func TestParseShadowsocks(t *testing.T) {
	userinfo := base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:pass"))
	raw := "ss://" + userinfo + "@example.net:8388#SS"

	server, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if server.Protocol != model.ProtocolShadowsocks {
		t.Fatalf("protocol = %q", server.Protocol)
	}
	if server.Address != "example.net" || server.Port != 8388 {
		t.Fatalf("address = %s:%d", server.Address, server.Port)
	}
}

func TestParseVMess(t *testing.T) {
	doc, err := json.Marshal(map[string]any{
		"ps":   "VMess node",
		"add":  "example.io",
		"port": "443",
		"id":   "uuid",
	})
	if err != nil {
		t.Fatal(err)
	}
	raw := "vmess://" + base64.RawStdEncoding.EncodeToString(doc)

	server, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if server.Protocol != model.ProtocolVMess {
		t.Fatalf("protocol = %q", server.Protocol)
	}
	if server.Name != "VMess node" || server.Address != "example.io" || server.Port != 443 {
		t.Fatalf("unexpected server: %+v", server)
	}
}

func TestParseUnsupported(t *testing.T) {
	if _, err := Parse("https://example.com"); err != ErrUnsupported {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}
