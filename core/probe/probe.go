// Package probe измеряет задержку до серверов.
package probe

import (
	"context"
	"net"
	"strconv"
	"time"
)

// TCP открывает TCP-соединение и возвращает задержку в миллисекундах.
func TCP(ctx context.Context, address string, port int, timeout time.Duration) (int, error) {
	dialer := net.Dialer{Timeout: timeout}
	start := time.Now()

	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(address, strconv.Itoa(port)))
	if err != nil {
		return 0, err
	}
	_ = conn.Close()

	return int(time.Since(start).Milliseconds()), nil
}
