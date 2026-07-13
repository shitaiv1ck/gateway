package authhttp

import (
	"encoding/json"
	"net/http"

	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
)

type LogoutRequest struct {
	AccessToken string `json:"access_token"`
}

func (h *AuthHTTP) LogoutHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke Logout handler")

		var request LogoutRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode request", err)

			return
		}

		refreshToken, err := r.Cookie("refresh_token")
		if err != nil {
			rw.ErrorResponse("failed to get refresh token from cookie", err)

			return
		}

		if err := h.client.Logout(r.Context(), refreshToken.Value, request.AccessToken); err != nil {
			rw.ErrorResponse("failed to logout user", err)

			return
		}

		rw.WriteHeader(http.StatusNoContent)
	}
}
