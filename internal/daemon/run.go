package daemon

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/controls"
	"github.com/bigelle/meshok/internal/database"
	"github.com/bigelle/meshok/internal/discovery"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type Daemon struct {
	deps *Deps
}

func NewDaemon(deps *Deps) (*Daemon, error) {
	if deps == nil {
		return nil, errors.New("empty server dependencies")
	}
	if deps.Db == nil {
		return nil, errors.New("no database connection")
	}
	if deps.State == nil {
		return nil, errors.New("failed to load app state")
	}

	if deps.Cfg == nil {
		deps.Cfg = &config.Config{
			LogLevel: zap.NewAtomicLevelAt(zap.InfoLevel),
		}
	}
	return &Daemon{
		deps: deps,
	}, nil
}

func (d *Daemon) Run() error {
	ctx, cancel := setupSignals()
	defer cancel()

	disco, err := d.setupDiscovery()
	if err != nil {
		return err
	}

	log := slog.Default()

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		info := disco.ServerInfo()
		log.Info("starting discovery service", "port", discovery.PORT, "instance name", info.InstanceName, "host name", info.HostName)
		return disco.Run(ctx)
	})
	group.Go(func() error {
		log.Info("listening unix socket for service controls")
		ctl := controls.NewControlServer(controls.ControlServerConfig{})
		return ctl.Run(ctx)
	})

	return group.Wait()
}

func (d *Daemon) setupDiscovery() (*discovery.Server, error) {
	store := database.NewDeviceStore(d.deps.Db)
	disco, err := discovery.NewServer(discovery.Config{
		DeviceID: d.deps.State.DeviceId,
		DeviceStore: &store,
	})
	if err != nil {
		return nil, err
	}
	return disco, nil
}

func setupSignals() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

