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
	Password string `json:"password"`
	NewEmail string `json:"new_email"`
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
