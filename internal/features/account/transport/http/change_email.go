package acchttp

import (
	"encoding/json"
	"fmt"
	"net/http"

	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
	"github.com/shitaiv1ck/gateway/internal/core/utils"
)

type ChangeEmailRequest struct {
	Password string `json:"password" example:"12345678"`
	NewEmail string `json:"new_email" example:"new@new.example"`
}

func (r *ChangeEmailRequest) Validate() error {
	if r.Password == "" {
		return fmt.Errorf("empty password: %w", errs.ErrInvalidArg)
	}

	if r.NewEmail == "" {
		return fmt.Errorf("empty new email: %w", errs.ErrInvalidArg)
	}

	return nil
}

// ChangeEmail godoc
// @Summary Change email
// @Description Change user's email
// @Tags account
// @Accept json
// @Param request body ChangeEmailRequest true "ChangeEmail's request body"
// @Param Authorization header string true "JWT token"
// @Success 200 "Email changed successfully"
// @Failure 400 {object} httpresponse.ErrorDTO "Bad Request"
// @Failure 401 {object} httpresponse.ErrorDTO "Unauthorized"
// @Failure 409 {object} httpresponse.ErrorDTO "Conflict"
// @Failure 500 {object} httpresponse.ErrorDTO "Internal Server Error"
// @Router /account/change-email [patch]
func (h *AccountHTTP) ChangeEmailHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke ChangeEmail handler")

		userID, err := utils.GetUserIDFromCtx(r.Context())
		if err != nil {
			rw.ErrorResponse("failed to get user id from context", err)

			return
		}

		var request ChangeEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode request", err)

			return
		}

		if err := request.Validate(); err != nil {
			rw.ErrorResponse("failed to validate request", err)

			return
		}

		if err := h.client.ChangeEmail(
			r.Context(),
			userID,
			request.Password,
			request.NewEmail,
		); err != nil {
			rw.ErrorResponse("failed to change email", err)

			return
		}

		rw.WriteHeader(http.StatusOK)
	}
}
