package domain

import "time"

type Session struct {
	AccessToken  string
	RefreshToken string
	TTL          time.Duration
}
