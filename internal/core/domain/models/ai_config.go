package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// AIConfig holds the configuration for AI-powered decision evaluation.
type AIConfig struct {
	ID                  string                 `json:"id"`
	ClientID            string                 `json:"client_id"`
	Name                string                 `json:"name"`
	Provider            string                 `json:"provider"`
	ModelID             string                 `json:"model_id"`
	PromptTemplate      string                 `json:"prompt_template"`
	Parameters          map[string]interface{} `json:"parameters,omitempty"`
	FallbackAction      string                 `json:"fallback_action,omitempty"`
	ConfidenceThreshold float64                `json:"confidence_threshold"`
	IsActive            bool                   `json:"is_active"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// NewAIConfig validates and returns an AIConfig with a generated ID.
func NewAIConfig(clientID, name, provider, modelID, promptTemplate string, confidenceThreshold float64) (*AIConfig, error) {
	if clientID == "" {
		return nil, fmt.Errorf("client_id cannot be empty")
	}
	if name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}
	if provider == "" {
		return nil, fmt.Errorf("provider cannot be empty")
	}
	if modelID == "" {
		return nil, fmt.Errorf("model_id cannot be empty")
	}
	if promptTemplate == "" {
		return nil, fmt.Errorf("prompt_template cannot be empty")
	}
	if confidenceThreshold < 0.0 || confidenceThreshold > 1.0 {
		return nil, fmt.Errorf("confidence_threshold must be between 0.0 and 1.0")
	}

	now := time.Now().UTC()
	return &AIConfig{
		ID:                  uuid.New().String(),
		ClientID:            clientID,
		Name:                name,
		Provider:            provider,
		ModelID:             modelID,
		PromptTemplate:      promptTemplate,
		Parameters:          make(map[string]interface{}),
		ConfidenceThreshold: confidenceThreshold,
		IsActive:            true,
		CreatedAt:           now,
		UpdatedAt:           now,
	}, nil
}

func (ac *AIConfig) Validate() error {
	if ac.ClientID == "" {
		return fmt.Errorf("client_id is required")
	}
	if ac.Provider == "" {
		return fmt.Errorf("provider is required")
	}
	if ac.ModelID == "" {
		return fmt.Errorf("model_id is required")
	}
	if ac.ConfidenceThreshold < 0.0 || ac.ConfidenceThreshold > 1.0 {
		return fmt.Errorf("confidence_threshold must be between 0.0 and 1.0")
	}
	return nil
}

func (ac *AIConfig) ToJSON() ([]byte, error) {
	return json.Marshal(ac)
}

func (ac *AIConfig) String() string {
	return fmt.Sprintf("AIConfig{id: %s, client: %s, provider: %s, model: %s}",
		ac.ID, ac.ClientID, ac.Provider, ac.ModelID)
}
