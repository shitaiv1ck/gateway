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

type LoginRequest struct {
	Email    string `json:"email" example:"example@example.com"`
	Password string `json:"password" example:"12345678"`
	AppID    int    `json:"app_id" example:"1"`
}

func (r *LoginRequest) Validate() error {
	if r.Email == "" {
		return fmt.Errorf("empty email: %w", errs.ErrInvalidArg)
	}

	if r.Password == "" {
		return fmt.Errorf("empty password: %w", errs.ErrInvalidArg)
	}

	if r.AppID <= 0 {
		return fmt.Errorf("invalid app ID: %w", errs.ErrInvalidArg)
	}

	return nil
}

type LoginResponse struct {
	AccessToken string `json:"access_token" example:"example.example.example"`
}

// Login godoc
// @Summary Login user
// @Description Login user in the system
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login's request body"
// @Success 201 {object} LoginResponse "Logged in user successfully"
// @Failure 400 {object} httpresponse.ErrorDTO "Bad Request"
// @Failure 401 {object} httpresponse.ErrorDTO "Unauthorized"
// @Failure 500 {object} httpresponse.ErrorDTO "Internal Server Error"
// @Router /auth/login [post]
func (h *AuthHTTP) LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke Login handler")

		var request LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode request", err)

			return
		}

		if err := request.Validate(); err != nil {
			rw.ErrorResponse("failed to validate request", err)

			return
		}

		session, err := h.client.Login(
			r.Context(),
			request.Email,
			request.Password,
			request.AppID,
		)
		if err != nil {
			rw.ErrorResponse("failed to login user", err)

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

		response := LoginResponse{AccessToken: session.AccessToken}

		rw.JsonResponse(response, http.StatusCreated)
	}
}
