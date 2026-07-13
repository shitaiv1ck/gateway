package httpserver

import (
	"fmt"
	"net/http"

	"github.com/shitaiv1ck/gateway/internal/core/repository/redis"
	"github.com/shitaiv1ck/gateway/internal/core/transport/http/middleware"
)

type ApiVersion string

const (
	ApiVersion1 ApiVersion = "v1"
	ApiVersion2 ApiVersion = "v2"
)

type APIRouter struct {
	*http.ServeMux
	apiVersion ApiVersion
}

func NewAPIRouter(v ApiVersion) *APIRouter {
	return &APIRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: v,
	}
}

func (r *APIRouter) RegisterRoutes(blacklist redis.Blacklist, routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)

		switch {
		case route.RequiresAuth:
			r.Handle(pattern, middleware.Auth(blacklist)(route.Handler))
		case route.RequiresCSRF:
			r.Handle(pattern, middleware.CSRF()(route.Handler))
		default:
			r.Handle(pattern, route.Handler)
		}
	}
}
