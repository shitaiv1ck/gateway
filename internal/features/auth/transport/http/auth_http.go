package authhttp

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/shitaiv1ck/gateway/internal/core/domain"
	httpserver "github.com/shitaiv1ck/gateway/internal/core/transport/http/server"
)

type AuthHTTP struct {
	client AuthClient
}

type AuthClient interface {
	Register(ctx context.Context, email string, password string) (int, error)
	Login(ctx context.Context, email string, password string, appID int) (domain.Session, error)
	Refresh(ctx context.Context, refreshToken string, appID int) (domain.Session, error)
	Logout(ctx context.Context, refreshToken string, accessToken string) error
}

func NewAuthHTTP(client AuthClient) *AuthHTTP {
	return &AuthHTTP{
		client: client,
	}
}

func (h *AuthHTTP) GetRoutes() []httpserver.Route {
	return []httpserver.Route{
		{
			Method:       "POST",
			Path:         "/auth/register",
			Handler:      h.RegisterHandler(),
			RequiresAuth: false,
			RequiresCSRF: false,
		},
		{
			Method:       "POST",
			Path:         "/auth/login",
			Handler:      h.LoginHandler(),
			RequiresAuth: false,
			RequiresCSRF: false,
		},
		{
			Method:       "POST",
			Path:         "/auth/refresh",
			Handler:      h.RefreshHandler(),
			RequiresAuth: false,
			RequiresCSRF: true,
		},
		{
			Method:       "POST",
			Path:         "/auth/logout",
			Handler:      h.LogoutHandler(),
			RequiresAuth: false,
			RequiresCSRF: true,
		},
	}
}

func generateCSRF() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}

	return base64.StdEncoding.EncodeToString(b)
}
