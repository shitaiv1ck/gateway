package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/logger"
	"github.com/shitaiv1ck/gateway/internal/core/repository/redis"
	httpresponse "github.com/shitaiv1ck/gateway/internal/core/transport/http/response"
	"github.com/shitaiv1ck/gateway/internal/core/utils"
)

type authType string

const (
	bearer authType = "Bearer"
)

func Auth(blacklist redis.Blacklist) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.FromCtx(r.Context())
			rw := httpresponse.NewRW(w, log)

			payload := r.Header.Get(string(auth))
			if payload == "" {
				rw.ErrorResponse("failed to get auth header", errs.ErrUnauth)

				return
			}

			token, err := getJWT(payload)
			if err != nil {
				rw.ErrorResponse("failed to get jwt", errs.ErrUnauth)

				return
			}

			jti, userID, err := parseToken(token)
			if err != nil {
				rw.ErrorResponse("failed to parse jwt token", err)

				return
			}

			isBlacklisted, err := blacklist.TokenIsBlacklisted(r.Context(), jti)
			if err != nil {
				rw.ErrorResponse("failed to check jwt in blacklist", err)

				return
			}

			if isBlacklisted {
				rw.ErrorResponse("jwt token is blacklisted", errs.ErrUnauth)

				return
			}

			ctx := context.WithValue(r.Context(), utils.UserID, userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func getJWT(payload string) (string, error) {
	data := strings.Split(payload, " ")

	if len(data) != 2 {
		return "", errs.ErrInvalidJWT
	}

	if data[0] != string(bearer) {
		return "", errs.ErrInvalidJWT
	}

	return data[1], nil
}

var jwtKey = []byte(os.Getenv("JWT_KEY"))

func parseToken(token string) (string, string, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errs.ErrInvalidJWT
		}

		return jwtKey, nil
	})
	if err != nil {
		return "", "", fmt.Errorf("%v: %w", err, errs.ErrInvalidJWT)
	}

	if claims.ID == "" {
		return "", "", errs.ErrInvalidJWT
	}

	if claims.Subject == "" {
		return "", "", errs.ErrInvalidJWT
	}

	if claims.ExpiresAt == nil || !claims.ExpiresAt.After(time.Now()) {
		return "", "", errs.ErrInvalidJWT
	}

	return claims.ID, claims.Subject, nil
}

func CSRF() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := logger.FromCtx(r.Context())
			rw := httpresponse.NewRW(w, log)

			csrfFromCookie, err := r.Cookie("csrf_token")
			if err != nil {
				rw.ErrorResponse("failed to get csrf token from cookie", errs.ErrUnauth)

				return
			}

			csrfFromHeader := r.Header.Get(string(csrf))
			if csrfFromHeader == "" {
				rw.ErrorResponse("failed to get csrf token from header", errs.ErrUnauth)

				return
			}

			if csrfFromCookie.Value != csrfFromHeader {
				rw.ErrorResponse("failed to validate csrf token", errs.ErrUnauth)

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
