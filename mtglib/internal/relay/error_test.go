package relay_test

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/9seconds/mtg/v2/essentials"
	"github.com/9seconds/mtg/v2/mtglib/internal/relay"
)

type failedDestination struct {
	essentials.Conn
	writeErr, closeErr error
	hit                chan struct{}
}

func (c *failedDestination) Write(b []byte) (int, error) {
	if c.writeErr != nil {
		close(c.hit)
		return 0, c.writeErr
	}
	return c.Conn.Write(b)
}

func (c *failedDestination) CloseWrite() error {
	if c.closeErr != nil {
		close(c.hit)
		return c.closeErr
	}
	return c.Conn.CloseWrite()
}

func TestRelayDestinationError(t *testing.T) {
	for _, tc := range []struct {
		name               string
		writeErr, closeErr error
	}{
		{"write-broken", errors.New("write failed"), nil},
		{"write-EOF", io.EOF, nil},
		{"close-broken", nil, errors.New("CloseWrite failed")},
		{"close-closed", nil, net.ErrClosed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, client := relayTCPPair(t)
			_, dst := relayTCPPair(t)
			w := &failedDestination{dst, tc.writeErr, tc.closeErr, make(chan struct{})}
			if _, err := io.WriteString(a, "request"); err != nil {
				t.Fatal(err)
			}
			if err := a.CloseWrite(); err != nil {
				t.Fatal(err)
			}

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				relay.Relay(ctx, loggerMock{}, w, client)
			}()

			select {
			case <-w.hit:
			case <-time.After(time.Second):
				t.Fatal("no failure observed")
			}
			select {
			case <-done:
				return
			case <-time.After(2 * time.Second):
				t.Error("reverse read stayed blocked after destination error")
			}
			cancel()
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("cancel failed")
			}
		})
	}
}
