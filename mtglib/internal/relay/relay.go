package relay

import (
	"context"
	"errors"
	"io"
	"net"

	"github.com/9seconds/mtg/v2/essentials"
)

func Relay(ctx context.Context, log Logger, telegramConn, clientConn essentials.Conn) {
	defer telegramConn.Close() //nolint: errcheck
	defer clientConn.Close()   //nolint: errcheck

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stop := context.AfterFunc(ctx, func() {
		telegramConn.Close() //nolint: errcheck
		clientConn.Close()   //nolint: errcheck
	})
	defer stop()

	closeChan := make(chan struct{})

	go func() {
		defer close(closeChan)

		pump(log, cancel, telegramConn, clientConn, "client -> telegram")
	}()

	pump(log, cancel, clientConn, telegramConn, "telegram -> client")

	<-closeChan
}

func pump(log Logger, cancel context.CancelFunc, dst, src essentials.Conn, direction string) {
	buf := acquireBuffer()
	defer releaseBuffer(buf)

	defer src.CloseRead() //nolint: errcheck

	// EOF on src only finishes this direction. The peer may still send a reply.
	n, err := io.CopyBuffer(dst, src, *buf)
	if err != nil {
		// A failed copy must also unblock the opposite direction.
		cancel()
		log.Printf("%s has been finished (written %d bytes): %v", direction, n, err)
	} else {
		log.Printf("%s has been finished", direction)
	}

	if err := dst.CloseWrite(); err != nil {
		cancel()
		if !errors.Is(err, net.ErrClosed) {
			log.Printf("%s: cannot close write side: %v", direction, err)
		}
	}
}
