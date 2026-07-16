package middleware

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
	"go.uber.org/zap"
)

func CORS() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowedOrigins := map[string]struct{}{
				"http://localhost:5050": {},

				"null": {},
			}

			origin := r.Header.Get(string(origin))

			if _, ok := allowedOrigins[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CSRF-Token")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(string(reqID))
			if id == "" {
				id = uuid.NewString()

				r.Header.Set(string(reqID), id)
			}

			w.Header().Set(string(reqID), id)

			next.ServeHTTP(w, r)
		})
	}
}

func Logger(log *logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			l := log.With(
				zap.String("request-id", r.Header.Get(string(reqID))),
				zap.String("method", r.Method),
				zap.String("url", r.URL.String()),
			)

			ctx := logger.CtxWithLogger(r.Context(), l)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.FromCtx(r.Context())
			rw := httpresponse.NewRW(w, log)

			log.Debug(">>> incoming HTTP request")
			next.ServeHTTP(rw, r)
			log.Debug("<<< done HTTP request",
				zap.Int("status-code", rw.GetStatusCode()),
			)
		})
	}
}

func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.FromCtx(r.Context())
			rw := httpresponse.NewRW(w, log)

			defer func() {
				if p := recover(); p != nil {
					rw.ErrorResponse("unexpected panic", fmt.Errorf("%v", p))

					return
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
