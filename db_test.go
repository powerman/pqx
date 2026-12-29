package pqx_test

import (
	"context"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/powerman/check"

	"github.com/powerman/pqx"
)

func TestEnsureTempDB_invalidConfig(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	_, _, err := pqx.EnsureTempDB(t.Context(), t.Name(), pqx.Config{Port: -1})
	t.Match(err, "invalid Port")
}

//nolint:paralleltest // Changes the global pqx.Dial, so it must finish before parallel tests start.
func TestEnsureTempDB_timeout(tt *testing.T) {
	// The server accepts a connection, but never replies.
	// It must be in memory, because time in synctest does not advance while waiting for a real network.
	origDial := pqx.Dial
	tt.Cleanup(func() { pqx.Dial = origDial })
	pqx.Dial = func(_, _ string, _ time.Duration) (net.Conn, error) {
		conn, _ := net.Pipe()
		return conn, nil
	}

	tests := []struct {
		cfgTimeout time.Duration
		ctxTimeout time.Duration
		want       time.Duration
	}{
		{0, 0, 3 * time.Second},
		{10 * time.Second, 0, 10 * time.Second},
		{0, 10 * time.Second, 10 * time.Second},
		{10 * time.Second, 5 * time.Second, 5 * time.Second},
		{5 * time.Second, 10 * time.Second, 5 * time.Second},
	}
	for _, tc := range tests {
		synctest.Test(tt, func(tt *testing.T) {
			t := check.Must(tt)

			ctx := t.Context()
			if tc.ctxTimeout != 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tc.ctxTimeout)
				defer cancel()
			}

			start := time.Now()
			_, _, err := pqx.EnsureTempDB(ctx, t.Name(), pqx.Config{
				SSLMode:        pqx.SSLDisable,
				ConnectTimeout: tc.cfgTimeout,
			})
			t.Match(err, "timeout")
			t.Equal(time.Since(start), tc.want)
		})
	}
}
