package httpserver

import "net/http"

type Route struct {
	Method       string
	Path         string
	Handler      http.HandlerFunc
	RequiresAuth bool
	RequiresCSRF bool
}
