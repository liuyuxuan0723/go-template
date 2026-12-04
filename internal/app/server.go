package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/liuyuxuan0723/go-template/internal/config"
	"github.com/liuyuxuan0723/go-template/internal/controller"
)

type Server struct {
	http    *http.Server
	metrics *http.Server
	config  config.HTTP
}

func NewServer(cfg config.HTTP, handler *controller.Handler, metrics *http.Server) *Server {
	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           handler.Router(),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	return &Server{http: server, metrics: metrics, config: cfg}
}

func (s *Server) Run(ctx context.Context) error {
	listenerConfig := net.ListenConfig{}
	httpListener, err := listenerConfig.Listen(ctx, "tcp", s.http.Addr)
	if err != nil {
		return fmt.Errorf("listen for HTTP on %s: %w", s.http.Addr, err)
	}

	metricsListener, err := listenerConfig.Listen(ctx, "tcp", s.metrics.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen for metrics on %s: %w", s.metrics.Addr, err), httpListener.Close())
	}

	serveErr := make(chan error, 2)
	go serve(s.http, httpListener, "http", serveErr)
	go serve(s.metrics, metricsListener, "metrics", serveErr)

	remaining := 2
	select {
	case err = <-serveErr:
		remaining--
	case <-ctx.Done():
	}

	log.Info().Msg("shutting down HTTP and metrics servers")
	err = errors.Join(err, s.shutdown())
	for range remaining {
		err = errors.Join(err, <-serveErr)
	}

	return err
}

func serve(server *http.Server, listener net.Listener, name string, result chan<- error) {
	log.Info().Str("server", name).Str("address", listener.Addr().String()).Msg("server listening")
	err := server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		result <- nil
		return
	}
	result <- fmt.Errorf("serve %s: %w", name, err)
}

func (s *Server) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
	defer cancel()

	result := make(chan error, 2)
	go stop(ctx, s.http, "http", result)
	go stop(ctx, s.metrics, "metrics", result)
	return errors.Join(<-result, <-result)
}

func stop(ctx context.Context, server *http.Server, name string, result chan<- error) {
	if err := server.Shutdown(ctx); err != nil {
		result <- fmt.Errorf("shut down %s: %w", name, errors.Join(err, server.Close()))
		return
	}
	result <- nil
}
