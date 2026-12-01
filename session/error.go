package session

import "errors"

var (
	ErrInvalidProfile = errors.New("invalid session profile")
	ErrInvalidTTL     = errors.New("session ttl must be positive")
)
