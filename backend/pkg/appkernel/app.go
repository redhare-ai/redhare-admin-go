package appkernel

import (
	"context"
	"errors"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"redhare-admin/pkg/applog"
)

// Server is the minimal lifecycle contract used by the local app kernel.
type Server interface {
	Start(context.Context) error
	Stop(context.Context) error
}

// App manages multiple transport servers and process signals.
type App struct {
	servers     []Server
	stopTimeout time.Duration
	logger      *log.Helper
}

// New creates a new instance.
func New(servers ...Server) *App {
	return &App{
		servers:     servers,
		stopTimeout: 10 * time.Second,
		logger:      log.NewHelper(log.With(log.DefaultLogger, "module", "appkernel")),
	}
}

// Run implements the Run method.
func (a *App) Run() error {
	if a == nil {
		return nil
	}

	ctx, stopSignal := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignal()

	errCh := make(chan error, len(a.servers))
	var wg sync.WaitGroup

	for _, srv := range a.servers {
		if srv == nil {
			continue
		}
		wg.Add(1)
		go func(s Server) {
			defer wg.Done()
			if err := s.Start(ctx); err != nil {
				// Ignore canceled-related stop path errors.
				if errors.Is(err, context.Canceled) {
					return
				}
				errCh <- err
			}
		}(srv)
	}

	var runErr error
	select {
	case <-ctx.Done():
		runErr = nil
	case runErr = <-errCh:
		if runErr != nil {
			a.logger.Errorf("server start/run error: %v", runErr)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.stopTimeout)
	defer cancel()

	for i := len(a.servers) - 1; i >= 0; i-- {
		srv := a.servers[i]
		if srv == nil {
			continue
		}
		if err := srv.Stop(shutdownCtx); err != nil {
			a.logger.Errorf("server stop error: %v", err)
			if runErr == nil {
				runErr = err
			}
		}
	}

	// Ensure all Start goroutines returned.
	// New creates a new instance.

	// Run implements the Run method.

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(a.stopTimeout):
		a.logger.Warn("server shutdown wait timed out")
	}

	if runErr != nil {
		return runErr
	}

	return nil
}
