package socket_server

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"slogger/cmd/receiver/socket_server/transport"
	"slogger/internal/modules/buffer"
	"slogger/internal/modules/service"
	"slogger/pkg/foundation/errs"
	"sync"
	"sync/atomic"
	"time"
)

// maxConcurrentHandlings bounds message-handling goroutines: when the limit is
// reached, connection loops block before reading the next message, creating
// natural backpressure instead of unbounded goroutine growth.
const maxConcurrentHandlings = 512

// keepAlivePeriod reaps peers that vanished without closing the connection. The
// transport no longer applies a read deadline to idle connections, so this is
// what keeps dead ones from accumulating.
const keepAlivePeriod = 30 * time.Second

// authReadTimeout bounds how long a newly accepted connection may sit without sending
// its initial authentication payload.
const authReadTimeout = 15 * time.Second

type Server struct {
	servContext            context.Context
	servCancel             context.CancelFunc
	network                string
	address                string
	listener               net.Listener
	buffer                 *buffer.Buffer
	service                *service.Service
	totalConnectionsCount  atomic.Uint64
	activeConnectionsCount atomic.Int64
	totalHandlingCount     atomic.Uint64
	activeHandlingCount    atomic.Int64
	handlingSemaphore      chan struct{}
	closing                atomic.Bool

	connsMu     sync.Mutex
	activeConns map[net.Conn]struct{}

	// Closed once stop() has finished letting go of everything it holds. Run waits on it
	// rather than returning the moment Accept fails, which is only the first thing stop()
	// does — main takes a returned Run for a server that has finished.
	stopped chan struct{}
}

type Stats struct {
	Connections struct {
		Total  uint64
		Active int64
	}
	Handling struct {
		Total  uint64
		Active int64
	}
}

func New(network string, address string) *Server {
	ctx, cancel := context.WithCancel(context.Background())

	return &Server{
		servContext:            ctx,
		servCancel:             cancel,
		network:                network,
		address:                address,
		buffer:                 buffer.Get(),
		service:                service.Get(),
		totalConnectionsCount:  atomic.Uint64{},
		activeConnectionsCount: atomic.Int64{},
		totalHandlingCount:     atomic.Uint64{},
		activeHandlingCount:    atomic.Int64{},
		handlingSemaphore:      make(chan struct{}, maxConcurrentHandlings),
		activeConns:            make(map[net.Conn]struct{}),
		stopped:                make(chan struct{}),
	}
}

func (s *Server) Run(ctx context.Context) error {
	listener, err := net.Listen(s.network, s.address)

	if err != nil {
		return errs.Err(err)
	}

	slog.Info("Socket server started on " + s.network + "//" + s.address)

	s.listener = listener

	runCtx, runCancel := context.WithCancel(ctx)
	defer runCancel()

	go func() {
		<-runCtx.Done()

		if ctx.Err() != nil {
			slog.Warn("Shutting down [socket server] by context")
			s.stop()
		}
	}()

	for {
		conn, err := listener.Accept()

		if err != nil {
			if s.closing.Load() {
				break
			}

			return errs.Err(err)
		}

		if tcpConn, ok := conn.(*net.TCPConn); ok {
			if err := tcpConn.SetKeepAlive(true); err != nil {
				slog.Warn("failed to enable keep-alive: " + err.Error())
			} else if err := tcpConn.SetKeepAlivePeriod(keepAlivePeriod); err != nil {
				slog.Warn("failed to set keep-alive period: " + err.Error())
			}
		}

		s.trackConn(conn)
		s.totalConnectionsCount.Add(1)
		s.activeConnectionsCount.Add(1)

		go func() {
			defer s.activeConnectionsCount.Add(-1)
			defer s.untrackConn(conn)

			err := s.handleConnection(conn)

			if err != nil && !s.closing.Load() {
				slog.Error(err.Error())
			}
		}()
	}

	if s.closing.Load() {
		<-s.stopped
	}

	return nil
}

func (s *Server) trackConn(conn net.Conn) {
	s.connsMu.Lock()
	s.activeConns[conn] = struct{}{}
	s.connsMu.Unlock()
}

func (s *Server) untrackConn(conn net.Conn) {
	s.connsMu.Lock()
	delete(s.activeConns, conn)
	s.connsMu.Unlock()
}

func (s *Server) closeActiveConns() {
	s.connsMu.Lock()
	conns := make([]net.Conn, 0, len(s.activeConns))
	for conn := range s.activeConns {
		conns = append(conns, conn)
	}
	s.connsMu.Unlock()

	for _, conn := range conns {
		_ = conn.Close()
	}
}

func (s *Server) handleConnection(conn net.Conn) error {
	tr := transport.NewTransport(conn)

	defer func(tr *transport.Transport) {
		_ = tr.Close()
	}(tr)

	if s.closing.Load() {
		err := tr.Write("server_is_closing")

		if err != nil {
			return errs.Err(err)
		}

		return nil
	}

	authPayload, err := tr.ReadWithTimeout(authReadTimeout)

	if err != nil {
		return errs.Err(err)
	}

	if authPayload == nil {
		return nil
	}

	var authMsg transport.AuthMessage

	if err := json.Unmarshal(authPayload, &authMsg); err != nil {
		_ = tr.Write("invalid auth message")

		return errs.Err(fmt.Errorf("cant parse auth message: %w", err))
	}

	serviceId, err := s.service.FindIdByToken(s.servContext, authMsg.ApiToken)

	if err != nil {
		_ = tr.Write("error at service searching")

		return errs.Err(err)
	}

	err = tr.Write("ok")

	if err != nil {
		return errs.Err(err)
	}

	for {
		message, err := tr.Read()

		if err != nil {
			return errs.Err(err)
		}

		if message == nil {
			return nil
		}

		slog.Debug(fmt.Sprintf("received message with len %d", len(message)))

		// Counted first and only then checked, rather than the other way round. The
		// drain in stop() raises `closing` and then reads this counter, so a message
		// that tested the flag before the raise and incremented after the read was
		// invisible to it — handled on a context the shutdown had already cancelled,
		// and lost, while its sender had been told it arrived.
		//
		// This way round the window cannot open: Go's atomics are sequentially
		// consistent, so a handler that reads `closing` as false has already published
		// its increment, and a drain that reads zero has therefore seen the raise win.
		s.activeHandlingCount.Add(1)

		if s.closing.Load() {
			s.activeHandlingCount.Add(-1)

			slog.Debug("closing socket server by request. message skipped.")

			if err := tr.Write("server_is_closing"); err != nil {
				return errs.Err(err)
			}

			return nil
		}

		// Acked while it is already counted, so the drain covers everything a sender
		// was told had arrived.
		err = tr.Write("received")

		if err != nil {
			s.activeHandlingCount.Add(-1)

			return errs.Err(err)
		}

		// Acquire after the ack, not before it: the cap still bounds handler
		// goroutines, but a full pool now delays reading the next message instead
		// of withholding the response to one already read, which is what senders
		// are waiting on.
		s.handlingSemaphore <- struct{}{}

		s.totalHandlingCount.Add(1)

		go func(msg []byte, serviceId int) {
			defer func() {
				s.activeHandlingCount.Add(-1)

				<-s.handlingSemaphore
			}()

			var tracesMsg transport.TracesMessage

			if err := json.Unmarshal(msg, &tracesMsg); err != nil {
				slog.Error(errs.Err(err).Error())

				return
			}

			creating, updating, err := tracesMsg.Decode()

			if err != nil {
				slog.Error(errs.Err(err).Error())

				return
			}

			if err := s.buffer.Save(s.servContext, serviceId, creating, updating); err != nil {
				slog.Error(errs.Err(err).Error())
			}
		}(message, serviceId)
	}
}

func (s *Server) GetStats() Stats {
	return Stats{
		Connections: struct {
			Total  uint64
			Active int64
		}{
			Total:  s.totalConnectionsCount.Load(),
			Active: s.activeConnectionsCount.Load(),
		},
		Handling: struct {
			Total  uint64
			Active int64
		}{
			Total:  s.totalHandlingCount.Load(),
			Active: s.activeHandlingCount.Load(),
		},
	}
}

// stop closes the listener, waits for in-flight message handlers, and closes active connections.
func (s *Server) stop() {
	s.closing.Store(true)
	defer close(s.stopped)

	var lastLog time.Time

	for {
		activeHandlingCount := s.activeHandlingCount.Load()

		if activeHandlingCount <= 0 {
			break
		}

		if lastLog.IsZero() || time.Since(lastLog) >= time.Second {
			slog.Warn(fmt.Sprintf("Waiting for [%d] handling to finish...", activeHandlingCount))
			lastLog = time.Now()
		}

		time.Sleep(50 * time.Millisecond)
	}

	if s.listener != nil {
		_ = s.listener.Close()
	}

	s.closeActiveConns()
	s.servCancel()

	slog.Warn("Socket server stopped")
}
