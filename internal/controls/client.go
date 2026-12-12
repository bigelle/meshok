package controls

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/bigelle/meshok/gen/control/v1/controlv1connect"
)

type ControlsClientConfig struct {
	SocketPath string
}

func NewControlsClient(cfg ControlsClientConfig) (*controlv1connect.ControlServiceClient, error) {
	if cfg.SocketPath == "" {
		return nil, errors.New("socket path is empty")
	}

	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "unix", cfg.SocketPath)
	}

	return newControlsClient(dial), nil
}

type dialer func(context.Context, string, string) (net.Conn, error)

func newControlsClient(dial dialer) *controlv1connect.ControlServiceClient {
	tr := &http.Transport{
		DialContext: dial,
		Protocols:   new(http.Protocols),
	}
	tr.Protocols.SetUnencryptedHTTP2(true)
	httpClient := &http.Client{Transport: tr}

	// the path is irrelevant, it would be ignored
	client := controlv1connect.NewControlServiceClient(httpClient, "http://localhost")
	return &client
}
