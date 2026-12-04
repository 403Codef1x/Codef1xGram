// Package link разбирает ссылки подписок в серверы Codef1xLink.
package link

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/codef1x/Codef1xGram/core/model"
)

// ErrUnsupported возвращается для неизвестной схемы ссылки.
var ErrUnsupported = errors.New("unsupported link scheme")

// Parse разбирает одну ссылку: vless://, vmess://, trojan:// или ss://.
func Parse(raw string) (model.Server, error) {
	raw = strings.TrimSpace(raw)
	switch {
	case strings.HasPrefix(raw, "vless://"):
		return parseStandard(raw, model.ProtocolVLESS)
	case strings.HasPrefix(raw, "trojan://"):
		return parseStandard(raw, model.ProtocolTrojan)
	case strings.HasPrefix(raw, "ss://"):
		return parseShadowsocks(raw)
	case strings.HasPrefix(raw, "vmess://"):
		return parseVMess(raw)
	default:
		return model.Server{}, ErrUnsupported
	}
}

func parseStandard(raw string, protocol model.Protocol) (model.Server, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Server{}, err
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || u.Hostname() == "" {
		return model.Server{}, errors.New("link has no host or port")
	}
	return model.Server{
		Name:     nameOr(u.Fragment, u.Hostname()),
		Protocol: protocol,
		Address:  u.Hostname(),
		Port:     port,
		Raw:      raw,
	}, nil
}

func parseShadowsocks(raw string) (model.Server, error) {
	body := strings.TrimPrefix(raw, "ss://")
	name := ""
	if i := strings.IndexByte(body, '#'); i >= 0 {
		name = body[i+1:]
		body = body[:i]
	}
	if i := strings.IndexByte(body, '?'); i >= 0 {
		body = body[:i]
	}

	if !strings.Contains(body, "@") {
		decoded, err := decodeBase64(body)
		if err != nil {
			return model.Server{}, err
		}
		body = string(decoded)
	}

	at := strings.LastIndexByte(body, '@')
	if at < 0 {
		return model.Server{}, errors.New("shadowsocks link has no userinfo")
	}
	hostPort := body[at+1:]
	host, port, ok := splitHostPort(hostPort)
	if !ok {
		return model.Server{}, errors.New("shadowsocks link has no host or port")
	}
	return model.Server{
		Name:     nameOr(name, host),
		Protocol: model.ProtocolShadowsocks,
		Address:  host,
		Port:     port,
		Raw:      raw,
	}, nil
}

func parseVMess(raw string) (model.Server, error) {
	body := strings.TrimPrefix(raw, "vmess://")
	if i := strings.IndexByte(body, '#'); i >= 0 {
		body = body[:i]
	}
	decoded, err := decodeBase64(body)
	if err != nil {
		return model.Server{}, err
	}

	var doc struct {
		PS   string `json:"ps"`
		Add  string `json:"add"`
		Port any    `json:"port"`
	}
	if err := json.Unmarshal(decoded, &doc); err != nil {
		return model.Server{}, err
	}
	port, err := toPort(doc.Port)
	if err != nil || doc.Add == "" {
		return model.Server{}, errors.New("vmess link has no host or port")
	}
	return model.Server{
		Name:     nameOr(doc.PS, doc.Add),
		Protocol: model.ProtocolVMess,
		Address:  doc.Add,
		Port:     port,
		Raw:      raw,
	}, nil
}

func decodeBase64(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	for _, enc := range []*base64.Encoding{
		base64.RawURLEncoding,
		base64.URLEncoding,
		base64.RawStdEncoding,
		base64.StdEncoding,
	} {
		if data, err := enc.DecodeString(value); err == nil {
			return data, nil
		}
	}
	return nil, errors.New("invalid base64 payload")
}

func splitHostPort(value string) (string, int, bool) {
	host, portText, ok := strings.Cut(value, ":")
	if !ok {
		return "", 0, false
	}
	port, err := strconv.Atoi(portText)
	if err != nil || host == "" {
		return "", 0, false
	}
	return host, port, true
}

func toPort(value any) (int, error) {
	switch v := value.(type) {
	case float64:
		return int(v), nil
	case string:
		return strconv.Atoi(v)
	default:
		return 0, errors.New("invalid port")
	}
}

func nameOr(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return fallback
	}
	if decoded, err := url.QueryUnescape(name); err == nil {
		return decoded
	}
	return name
}
