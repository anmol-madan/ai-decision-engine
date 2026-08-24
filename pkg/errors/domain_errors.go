package errors

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrInvalidInput   = errors.New("invalid input")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrForbidden      = errors.New("forbidden")
	ErrRuleEvaluation = errors.New("rule evaluation failed")
	ErrAIUnavailable  = errors.New("ai engine unavailable")
	ErrActionFailed   = errors.New("action execution failed")
	ErrIdempotency    = errors.New("duplicate request")
)
