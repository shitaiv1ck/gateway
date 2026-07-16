package httpresponse

import (
	"encoding/json"
	"errors"
	"net/http"

	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	"go.uber.org/zap"
)

type ErrorDTO struct {
	Message string `json:"message" example:"short error message"`
	Error   string `json:"error" example:"full error message"`
}

type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
	log        *logger.Logger
}

func NewRW(w http.ResponseWriter, log *logger.Logger) *ResponseWriter {
	return &ResponseWriter{
		ResponseWriter: w,
		log:            log,
	}
}

func (rw *ResponseWriter) ErrorResponse(msg string, err error) {
	errorDTO := ErrorDTO{
		Message: msg,
		Error:   err.Error(),
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(setStatusCode(err))

	if rw.statusCode == http.StatusInternalServerError {
		rw.log.Error(msg, zap.Error(err))
	} else {
		rw.log.Warn(msg, zap.Error(err))
	}

	if err := json.NewEncoder(rw).Encode(errorDTO); err != nil {
		panic(err)
	}
}

func (rw *ResponseWriter) JsonResponse(dest any, statusCode int) {
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(statusCode)

	if err := json.NewEncoder(rw).Encode(dest); err != nil {
		panic(err)
	}
}

func (rw *ResponseWriter) WriteHeader(statusCode int) {
	rw.ResponseWriter.WriteHeader(statusCode)
	rw.statusCode = statusCode
}

func (rw *ResponseWriter) GetStatusCode() int {
	return rw.statusCode
}

func setStatusCode(err error) int {
	switch {
	case errors.Is(err, errs.ErrInvalidArg):
		return http.StatusBadRequest
	case errors.Is(err, errs.ErrInvalidJWT):
		return http.StatusUnauthorized
	case errors.Is(err, errs.ErrAlreadyExists):
		return http.StatusConflict
	case errors.Is(err, errs.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, errs.ErrUnauth):
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}
