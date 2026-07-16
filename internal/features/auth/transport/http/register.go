package authhttp

import (
	"encoding/json"
	"fmt"
	"net/http"

	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
)

type RegisterRequest struct {
	Email    string `json:"email" example:"example@example.com"`
	Password string `json:"password" example:"12345678"`
}

func (r *RegisterRequest) Validate() error {
	if r.Email == "" {
		return fmt.Errorf("empty email: %w", errs.ErrInvalidArg)
	}

	if r.Password == "" {
		return fmt.Errorf("empty password: %w", errs.ErrInvalidArg)
	}

	return nil
}

type RegisterResponse struct {
	UserID int `json:"user_id" example:"1"`
}

// Register godoc
// @Summary Register user
// @Description Register user in the system
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Register's request body"
// @Success 201 {object} RegisterResponse "Registered user successfully"
// @Failure 400 {object} httpresponse.ErrorDTO "Bad Request"
// @Failure 409 {object} httpresponse.ErrorDTO "Conflict"
// @Failure 500 {object} httpresponse.ErrorDTO "Internal Server Error"
// @Router /auth/register [post]
func (h *AuthHTTP) RegisterHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke Register handler")

		var request RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode http request", err)

			return
		}

		if err := request.Validate(); err != nil {
			rw.ErrorResponse("failed to validate http request", err)

			return
		}

		userID, err := h.client.Register(r.Context(), request.Email, request.Password)
		if err != nil {
			rw.ErrorResponse("failed to register user", err)

			return
		}

		response := RegisterResponse{UserID: userID}

		rw.JsonResponse(response, http.StatusCreated)
	}
}
