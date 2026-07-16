package authhttp

import (
	"encoding/json"
	"net/http"

	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
)

type LogoutRequest struct {
	AccessToken string `json:"access_token" example:"example.example.example"`
}

// Logout godoc
// @Summary Logout user
// @Description Logout user from the system
// @Tags auth
// @Accept json
// @Param request body LogoutRequest false "Logout's request body"
// @Param X-CSRF-Token header string true "CSRF token"
// @Success 204 "Logged out user successfully"
// @Failure 400 {object} httpresponse.ErrorDTO "Bad Request"
// @Failure 401 {object} httpresponse.ErrorDTO "Unauthorized"
// @Failure 500 {object} httpresponse.ErrorDTO "Internal Server Error"
// @Router /auth/logout [post]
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
