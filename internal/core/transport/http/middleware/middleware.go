package middleware

import "net/http"

type requestHeader string

const (
	auth   requestHeader = "Authorization"
	reqID  requestHeader = "X-Request-ID"
	csrf   requestHeader = "X-CSRF-Token"
	origin requestHeader = "Origin"
)

type Middleware func(next http.Handler) http.Handler

func ChainMiddleware(h http.Handler, m ...Middleware) http.Handler {
	if len(m) == 0 {
		return h
	}

	for i := len(m) - 1; i >= 0; i-- {
		h = m[i](h)
	}

	return h
}
