package controls

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect"
	controlv1 "github.com/bigelle/meshok/gen/control/v1"
	"github.com/bigelle/meshok/gen/control/v1/controlv1connect"
	"github.com/bigelle/meshok/internal/discovery"
	"google.golang.org/protobuf/types/known/emptypb"
)

// DefaultSocketPath is a path for the socket file 
// that should only be used as a fallback option
const DefaultSocketPath = "/tmp/meshok.sock"

type ControlServerConfig struct {
	Log         *slog.Logger
	DeviceStore discovery.DeviceStore
	SocketPath  string
}

func NewControlServer(cfg ControlServerConfig) (*ControlServer, error) {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}

	if cfg.DeviceStore == nil {
		return nil, errors.New("device store is nil")
	}
	if cfg.SocketPath == "" {
		return nil, errors.New("missing socket path")
	}

	return &ControlServer{
		logger: cfg.Log,
		store:  cfg.DeviceStore,
		sock:   cfg.SocketPath,
	}, nil
}

type DeviceStore interface {
}

type ControlServer struct {
	logger *slog.Logger
	sock   string
	store  DeviceStore
}

func (s *ControlServer) logRequestInterceptor(next connect.UnaryFunc) connect.UnaryFunc {
	return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
		start := time.Now()
		resp, err := next(ctx, req)
		dur := time.Since(start)

		if err != nil {
			s.logger.Error("error handling request", "error", err, "duration", dur)
		} else {
			s.logger.Debug("handled request", "procedure", req.Spec().Procedure, "duration", dur)
		}

		return resp, err
	}
}

func (s *ControlServer) Status(ctx context.Context, req *connect.Request[emptypb.Empty]) (*connect.Response[controlv1.StatusResponse], error) {
	return &connect.Response[controlv1.StatusResponse]{
		Msg: &controlv1.StatusResponse{
			Operational: true,
		},
	}, nil
}

func (s *ControlServer) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	path, handler := controlv1connect.NewControlServiceHandler(s,
		connect.WithInterceptors(connect.UnaryInterceptorFunc(s.logRequestInterceptor)),
	)
	mux.Handle(path, handler)

	if _, err := net.DialTimeout("unix", s.sock, time.Second); err == nil {
		return errors.New("the daemon is already online")
	}
	// TODO: use the following block of code as a fallback,
	// and try to first get the listener from systemd (on Linux).
	// Also need to think about what to do on Windows in the future
	_ = os.Remove(s.sock)
	l, err := net.Listen("unix", s.sock)
	if err != nil {
		return err
	}
	defer l.Close()
	if err := os.Chmod(s.sock, 0o660); err != nil {
		return err
	}

	baseCtx, baseCancel := context.WithCancel(context.Background())
	defer baseCancel()
	srv := &http.Server{
		Handler:     mux,
		Protocols:   new(http.Protocols),
		BaseContext: func(l net.Listener) context.Context { return baseCtx },
	}
	srv.Protocols.SetUnencryptedHTTP2(true)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(l) }()
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		baseCancel()
		_ = srv.Close()
	}

	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
