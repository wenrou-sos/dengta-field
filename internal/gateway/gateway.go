package gateway

import (
	"context"
	"dengta-field/internal/domain"
)

type Result struct {
	Accepted  bool
	Retryable bool
	Code      string
	Message   string
}
type Gateway interface {
	Send(context.Context, domain.Command) (Result, error)
}
