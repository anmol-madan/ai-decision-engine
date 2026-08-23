package models

import (
	"encoding/json"
	"fmt"
	"time"
)

// Event triggers a decision. Identified by ID, not contents.
type Event struct {
	ID             string                 `json:"id"`
	ClientID       string                 `json:"client_id"`
	EventType      string                 `json:"event_type"`
	Payload        map[string]interface{} `json:"payload"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
	IdempotencyKey string                 `json:"idempotency_key,omitempty"`
}

// NewEvent validates inputs and stamps the current time.
// idempotencyKey comes from X-Idempotency-Key header; empty string means generate from payload.
func NewEvent(id, clientID, eventType, idempotencyKey string, payload map[string]interface{}) (*Event, error) {
	if id == "" {
		return nil, fmt.Errorf("event id cannot be empty")
	}
	if clientID == "" {
		return nil, fmt.Errorf("event client_id cannot be empty")
	}
	if eventType == "" {
		return nil, fmt.Errorf("event event_type cannot be empty")
	}
	if payload == nil {
		payload = make(map[string]interface{})
	}

	event := &Event{
		ID:        id,
		ClientID:  clientID,
		EventType: eventType,
		Payload:   payload,
		Metadata:  make(map[string]interface{}),
		Timestamp: time.Now().UTC(),
	}

	if idempotencyKey == "" {
		event.IdempotencyKey = event.PayloadHash()
	} else {
		event.IdempotencyKey = idempotencyKey
	}

	return event, nil
}

// Validate is used after deserialization (e.g., from queue).
func (e *Event) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("event id is required")
	}
	if e.ClientID == "" {
		return fmt.Errorf("event client_id is required")
	}
	if e.EventType == "" {
		return fmt.Errorf("event event_type is required")
	}
	if e.Payload == nil {
		return fmt.Errorf("event payload is required")
	}
	return nil
}

func (e *Event) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// PayloadHash returns a short deterministic hash for idempotency checks.
func (e *Event) PayloadHash() string {
	data, _ := json.Marshal(e.Payload)
	return fmt.Sprintf("%x", data)[:16]
}

func (e *Event) String() string {
	return fmt.Sprintf("Event{id: %s, client: %s, type: %s}", e.ID, e.ClientID, e.EventType)
}
