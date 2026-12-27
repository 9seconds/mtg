package relay_test

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/9seconds/mtg/v2/mtglib/internal/relay"
	"github.com/stretchr/testify/require"
)

func relayTCPPair(t *testing.T) (*net.TCPConn, *net.TCPConn) {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	defer listener.Close() //nolint:errcheck

	deadline := time.Now().Add(5 * time.Second)
	require.NoError(t, listener.SetDeadline(deadline))
	peer, err := net.DialTimeout("tcp4", listener.Addr().String(), 5*time.Second)
	require.NoError(t, err)
	t.Cleanup(func() { _ = peer.Close() })
	local, err := listener.AcceptTCP()
	require.NoError(t, err)
	t.Cleanup(func() { _ = local.Close() })
	require.NoError(t, peer.SetDeadline(deadline))
	require.NoError(t, local.SetDeadline(deadline))

	tcp, ok := peer.(*net.TCPConn)
	require.True(t, ok)
	return tcp, local
}

func TestRelayHalfClose(t *testing.T) {
	for _, first := range []string{"client", "server"} {
		t.Run(first, func(t *testing.T) {
			client, clientSide := relayTCPPair(t)
			telegram, telegramSide := relayTCPPair(t)
			if first == "server" {
				client, telegram = telegram, client
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			done := make(chan struct{})
			go func() {
				defer close(done)
				relay.Relay(ctx, loggerMock{}, telegramSide, clientSide)
			}()

			_, err := io.WriteString(client, "query")
			require.NoError(t, err)
			require.NoError(t, client.CloseWrite())
			req, err := io.ReadAll(telegram)
			require.NoError(t, err)
			require.Equal(t, "query", string(req))

			_, err = io.WriteString(telegram, "reply")
			require.NoError(t, err)
			if err := telegram.CloseWrite(); err != nil {
				t.Errorf("peer write shutdown: %v", err)
			}
			resp, err := io.ReadAll(client)
			require.NoError(t, err)
			require.Equal(t, "reply", string(resp))

			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Fatal("relay did not finish")
			}
		})
	}
}

// A read failure must stop both directions even when the other peer stays idle.
func TestRelayReadError(t *testing.T) {
	_, client := relayTCPPair(t)
	_, server := relayTCPPair(t)
	require.NoError(t, client.SetReadDeadline(time.Now().Add(-time.Second)))
	done := make(chan struct{})
	go func() {
		defer close(done)
		relay.Relay(t.Context(), loggerMock{}, server, client)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("relay left the other reader blocked")
	}
}
