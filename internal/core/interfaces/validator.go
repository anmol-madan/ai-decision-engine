package interfaces

import "context"

type Validator interface {
	ValidateAuth(ctx context.Context, token string) (map[string]interface{}, error)
	ValidateSchema(ctx context.Context, payload []byte, eventType string) error
}
