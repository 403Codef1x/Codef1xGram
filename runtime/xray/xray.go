// Package xray — адаптер Xray-core для Codef1xLink.
//
// Фаза 1: стабильное имя рантайма без зависимости от xray-core, чтобы
// bind/ мог собраться. В фазе 2 сюда добавляется обёртка над Xray
// (сборка конфига, запуск SOCKS5 inbound, счётчики трафика).
package xray

import (
	"context"
	"errors"

	"github.com/codef1x/Codef1xGram/core/tunnel"
)

// Name — имя рантайма в реестре.
const Name = "xray"

func init() {
	tunnel.Register(Name, func() tunnel.Instance { return &runtime{} })
}

type runtime struct{}

func (r *runtime) Start(context.Context, []byte) error {
	return errors.New("xray runtime is not wired yet")
}

func (r *runtime) Stop() error {
	return nil
}
