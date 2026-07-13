package authhttp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
)

type RefreshRequest struct {
	AppID int `json:"app_id"`
}

type RefreshResponse struct {
	AccessToken string `json:"access_token"`
}

func (r *RefreshRequest) Validate() error {
	if r.AppID <= 0 {
		return fmt.Errorf("invalid app ID: %w", errs.ErrInvalidArg)
	}

	return nil
}

func (h *AuthHTTP) RefreshHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke Refresh handler")

		refreshToken, err := r.Cookie("refresh_token")
		if err != nil {
			rw.ErrorResponse("failed to get refresh token from cookie", errs.ErrUnauth)

			return
		}

		var request RefreshRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode request", err)

			return
		}

		if err := request.Validate(); err != nil {
			rw.ErrorResponse("failed to validate request", err)

			return
		}

		session, err := h.client.Refresh(r.Context(), refreshToken.Value, request.AppID)
		if err != nil {
			rw.ErrorResponse("failed to refresh session", err)

			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    session.RefreshToken,
			Path:     "/",
			SameSite: http.SameSiteLaxMode,
			HttpOnly: true,
			Expires:  time.Now().Add(session.TTL),
		})

		http.SetCookie(w, &http.Cookie{
			Name:     "csrf_token",
			Value:    generateCSRF(),
			Path:     "/",
			SameSite: http.SameSiteLaxMode,
			HttpOnly: false,
			Expires:  time.Now().Add(session.TTL),
		})

		response := RefreshResponse{AccessToken: session.AccessToken}

		rw.JsonResponse(response, http.StatusCreated)
	}
}
