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
	"google.golang.org/protobuf/types/known/emptypb"
)

type ControlServerConfig struct {
	Log *slog.Logger
}

func NewControlServer(cfg ControlServerConfig) *ControlServer {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}

	return &ControlServer{
		log: cfg.Log,
	}
}

type ControlServer struct {
	log *slog.Logger
}

func (s *ControlServer) Status(ctx context.Context, req *connect.Request[emptypb.Empty]) (*connect.Response[controlv1.StatusResponse], error) {
	return nil, nil
}

const sock = "/tmp/meshok.sock"

func (s *ControlServer) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	path, handler := controlv1connect.NewControlServiceHandler(&ControlServer{})
	mux.Handle(path, handler)

	// TODO: use the following block of code as a fallback,
	// and try to first get the listener from systemd (on Linux).
	// Also need to think about what to do on Windows in the future
	_ = os.Remove(sock)
	l, err := net.Listen("unix", sock)
	if err != nil {
		return err
	}
	defer l.Close()
	if err := os.Chmod(sock, 0o660); err != nil {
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
