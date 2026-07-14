package utils

import (
	"context"
	"fmt"
	"strconv"

	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
)

type CtxKey string

const (
	UserID CtxKey = "user_id"
	LogKey CtxKey = "log"
)

func GetUserIDFromCtx(ctx context.Context) (int, error) {
	value := ctx.Value(UserID).(string)

	num, err := strconv.Atoi(value)
	if err != nil {
		return -1, fmt.Errorf("failed to convert %v to int: %w", value, errs.ErrInvalidArg)
	}

	return num, nil
}
