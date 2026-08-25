package interfaces

import "context"

// EventPublisher is a raw byte pipe. []byte keeps the contract symmetric and pushes serialization decisions (JSON, protobuf) to the caller.
type EventPublisher interface {
	Publish(ctx context.Context, topic string, payload []byte) error
	Subscribe(ctx context.Context, topic string, handler func([]byte) error) error
}
