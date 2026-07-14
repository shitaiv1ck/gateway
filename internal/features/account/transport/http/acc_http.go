package acchttp

import (
	"context"

	httpserver "github.com/shitaiv1ck/gateway/internal/core/transport/http/server"
)

type AccountHTTP struct {
	client AccountClient
}

type AccountClient interface {
	ChangePassword(ctx context.Context, userID int, oldPassword string, newPassword string) error
	ChangeEmail(ctx context.Context, userID int, password string, newEmail string) error
}

func NewAccountHTTP(client AccountClient) *AccountHTTP {
	return &AccountHTTP{
		client: client,
	}
}

func (h *AccountHTTP) GetRoutes() []httpserver.Route {
	return []httpserver.Route{
		{
			Method:       "PATCH",
			Path:         "/account/change-password",
			Handler:      h.ChangePasswordHandler(),
			RequiresAuth: true,
			RequiresCSRF: false,
		},
		{
			Method:       "PATCH",
			Path:         "/account/change-email",
			Handler:      h.ChangeEmailHandler(),
			RequiresAuth: true,
			RequiresCSRF: false,
		},
	}
}
