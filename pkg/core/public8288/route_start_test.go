package public8288

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"testing"
)

func TestPublicInitialDialIsDistinctFromLostReply(t *testing.T) {
	c := &Client{cfg: Config{Socket: filepath.Join(t.TempDir(), "offline")}}
	calls := 0
	attempt := func(*session) error { calls++; return errDisconnected }
	if err := c.remote(context.Background(), attempt); !errors.Is(err, ErrRouteNotStarted) || calls != 0 {
		t.Fatal(err, calls)
	}
	a, b := net.Pipe()
	defer b.Close()
	c.conn = &session{Conn: a}
	if err := c.remote(context.Background(), attempt); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrRouteNotStarted) || calls != 1 {
		t.Fatal(err, calls)
	}
}
