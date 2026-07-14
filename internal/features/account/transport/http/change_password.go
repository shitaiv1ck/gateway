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

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (r *ChangePasswordRequest) Validate() error {
	if r.OldPassword == "" {
		return fmt.Errorf("empty old password: %w", errs.ErrInvalidArg)
	}

	if r.NewPassword == "" {
		return fmt.Errorf("empty new password: %w", errs.ErrInvalidArg)
	}

	return nil
}

func (h *AccountHTTP) ChangePasswordHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log := logger.FromCtx(r.Context())
		rw := httpresponse.NewRW(w, log)

		log.Debug("invoke ChangePassword handler")

		userID, err := utils.GetUserIDFromCtx(r.Context())
		if err != nil {
			rw.ErrorResponse("failed to get user ID from context", err)

			return
		}

		var request ChangePasswordRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			rw.ErrorResponse("failed to decode request", err)

			return
		}

		if err := request.Validate(); err != nil {
			rw.ErrorResponse("failed to validate request", err)

			return
		}

		if err := h.client.ChangePassword(
			r.Context(),
			userID,
			request.OldPassword,
			request.NewPassword,
		); err != nil {
			rw.ErrorResponse("failed to change password", err)

			return
		}

		rw.WriteHeader(http.StatusOK)
	}
}
