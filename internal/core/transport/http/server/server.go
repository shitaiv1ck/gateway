package httpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/shitaiv1ck/gateway/internal/core/logger"
)

type HTTPServer struct {
	config Config
	mux    *http.ServeMux
	log    *logger.Logger
}

func NewHTTPServer(config Config, log *logger.Logger) *HTTPServer {
	return &HTTPServer{
		config: config,
		mux:    http.NewServeMux(),
		log:    log,
	}
}

func (s *HTTPServer) RegisterAPIRouters(routers ...*APIRouter) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)

		s.mux.Handle(prefix+"/", http.StripPrefix(prefix, router))
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:    s.config.Addr,
		Handler: s.mux,
	}

	errChan := make(chan error)

	go func() {
		defer close(errChan)

		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.Timeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
		}
	case err := <-errChan:
		return err
	}

	return nil
}
