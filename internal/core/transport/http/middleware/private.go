package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	errs "github.com/shitaiv1ck/gateway/internal/core/errors"
	"github.com/shitaiv1ck/gateway/internal/core/repository/redis"
	"github.com/shitaiv1ck/gateway/internal/core/utils"
)

type requestHeader string

const (
	auth requestHeader = "Authorization"
)

type authType string

const (
	bearer authType = "Bearer"
)

func Auth(blacklist redis.Blacklist) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			payload := r.Header.Get(string(auth))
			if payload == "" {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}

			token, err := getJWT(payload)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}

			jti, userID, err := parseToken(token)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)

				return
			}

			isBlacklisted, err := blacklist.TokenIsBlacklisted(r.Context(), jti)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)

				return
			}

			if isBlacklisted {
				w.WriteHeader(http.StatusUnauthorized)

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
		return "", "", err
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
