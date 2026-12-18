package httpserver

import (
	"aglad/itktest/internal/wallet/infra/config"
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Server struct {
	server *http.Server
}

func NewServer(
	cfg config.Config,
	handler http.Handler,
) *Server {
	return &Server{
		server: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
			Handler: handler,
		},
	}
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutDownCtx, cancel := context.WithTimeout(context.Background(), 30 * time.Second)
		defer cancel()

		err := s.server.Shutdown(shutDownCtx)
		if err != nil {
			s.server.Close()
		}
		return nil
	}
}
