// Package tunnel задаёт интерфейс туннельного рантайма и его реестр.
// Конкретные ядра (Xray, sing-box) регистрируются на старте, чтобы core/
// оставался свободным от тяжёлых зависимостей.
package tunnel

import (
	"context"
	"errors"
)

// ErrNotRegistered возвращается, если запрошенный рантайм не подключён.
var ErrNotRegistered = errors.New("tunnel runtime is not registered")

// Instance — работающий туннель.
type Instance interface {
	Start(ctx context.Context, config []byte) error
	Stop() error
}

var registry = map[string]func() Instance{}

// Register добавляет фабрику рантайма.
func Register(name string, factory func() Instance) {
	registry[name] = factory
}

// New создаёт экземпляр зарегистрированного рантайма.
func New(name string) (Instance, error) {
	factory, ok := registry[name]
	if !ok {
		return nil, ErrNotRegistered
	}
	return factory(), nil
}

// Names возвращает список доступных рантаймов.
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}
