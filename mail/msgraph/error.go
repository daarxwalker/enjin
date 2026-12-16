package msgraph

import (
	"errors"
	"fmt"
	"time"
)

var ErrMessageTooLarge = errors.New("message is too large for microsoft graph")

// SignInError is a refused request for the application token. Codes are the
// numbers of the AADSTS errors, such as 7000222 for an expired client secret.
type SignInError struct {
	Code    string
	Message string
	Codes   []int
	Status  int
}

func (e *SignInError) Error() string {
	return fmt.Sprintf("microsoft sign-in responded %d: %s: %s", e.Status, e.Code, e.Message)
}

// SendError is a message refused by Graph. RetryAfter is zero when Graph did
// not say how long to wait.
type SendError struct {
	Code       string
	Message    string
	Status     int
	RetryAfter time.Duration
}

func (e *SendError) Error() string {
	return fmt.Sprintf("microsoft graph responded %d: %s: %s", e.Status, e.Code, e.Message)
}
