package model

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("model not found")

// Model represents a registered logical model bound to a provider channel and modality.
type Model struct {
	ID               string          `json:"id"`
	DisplayName      string          `json:"displayName"`
	ProviderID       string          `json:"providerId"`
	ProviderName     string          `json:"providerName,omitempty"`
	ChannelID        string          `json:"channelId"`
	ProviderModelID  string          `json:"providerModelId"`
	Modality         string          `json:"modality"` // text | image | audio | video
	Priority         int             `json:"priority"`
	PriceInputPer1M  float64         `json:"priceInputPer1M"`
	PriceOutputPer1M float64         `json:"priceOutputPer1M"`
	ParamSchema      json.RawMessage `json:"paramSchema"`
	Enabled          bool            `json:"enabled"`
	CreatedAt        string          `json:"createdAt"`
	UpdatedAt        string          `json:"updatedAt"`
}

// ModelInput is used to create or update a registered model.
type ModelInput struct {
	DisplayName      string          `json:"displayName"`
	ProviderID       string          `json:"providerId"`
	ChannelID        string          `json:"channelId"`
	ProviderModelID  string          `json:"providerModelId"`
	Modality         string          `json:"modality"`
	Priority         int             `json:"priority"`
	PriceInputPer1M  float64         `json:"priceInputPer1M"`
	PriceOutputPer1M float64         `json:"priceOutputPer1M"`
	ParamSchema      json.RawMessage `json:"paramSchema,omitempty"`
	Enabled          *bool           `json:"enabled,omitempty"`
}

// Service manages the Model Registry in SQLite.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(ctx context.Context, modality string) ([]Model, error) {
	var rows *sql.Rows
	var err error
	modality = strings.ToLower(strings.TrimSpace(modality))

	baseQuery := `
		SELECT m.id, m.display_name, m.provider_id, COALESCE(p.name, ''), m.channel_id,
		       m.provider_model_id, m.modality, m.priority, m.price_input_per_1m,
		       m.price_output_per_1m, m.param_schema_json, m.enabled, m.created_at, m.updated_at
		FROM models m
		LEFT JOIN providers p ON p.id = m.provider_id
	`
	if modality != "" {
		rows, err = s.db.QueryContext(ctx, baseQuery+` WHERE m.modality = ? ORDER BY m.priority ASC, m.created_at ASC`, modality)
	} else {
		rows, err = s.db.QueryContext(ctx, baseQuery+` ORDER BY m.modality ASC, m.priority ASC, m.created_at ASC`)
	}
	if err != nil {
		return nil, fmt.Errorf("list models: %w", err)
	}
	defer rows.Close()

	items := make([]Model, 0)
	for rows.Next() {
		var m Model
		var schemaStr string
		var enabledInt int
		if err := rows.Scan(
			&m.ID, &m.DisplayName, &m.ProviderID, &m.ProviderName, &m.ChannelID,
			&m.ProviderModelID, &m.Modality, &m.Priority, &m.PriceInputPer1M,
			&m.PriceOutputPer1M, &schemaStr, &enabledInt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan model: %w", err)
		}
		m.Enabled = enabledInt != 0
		m.ParamSchema = json.RawMessage(schemaStr)
		items = append(items, m)
	}
	return items, rows.Err()
}

func (s *Service) Get(ctx context.Context, id string) (*Model, error) {
	var m Model
	var schemaStr string
	var enabledInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT m.id, m.display_name, m.provider_id, COALESCE(p.name, ''), m.channel_id,
		       m.provider_model_id, m.modality, m.priority, m.price_input_per_1m,
		       m.price_output_per_1m, m.param_schema_json, m.enabled, m.created_at, m.updated_at
		FROM models m
		LEFT JOIN providers p ON p.id = m.provider_id
		WHERE m.id = ?
	`, id).Scan(
		&m.ID, &m.DisplayName, &m.ProviderID, &m.ProviderName, &m.ChannelID,
		&m.ProviderModelID, &m.Modality, &m.Priority, &m.PriceInputPer1M,
		&m.PriceOutputPer1M, &schemaStr, &enabledInt, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.Enabled = enabledInt != 0
	m.ParamSchema = json.RawMessage(schemaStr)
	return &m, nil
}

func (s *Service) Create(ctx context.Context, in ModelInput) (*Model, error) {
	if strings.TrimSpace(in.ProviderID) == "" || strings.TrimSpace(in.ProviderModelID) == "" {
		return nil, errors.New("providerId and providerModelId are required")
	}
	modality := normalizeModality(in.Modality)
	if modality == "" {
		return nil, errors.New("modality must be one of text, image, audio, video")
	}

	channelID := strings.TrimSpace(in.ChannelID)
	if channelID == "" {
		// Automatically pick a channel under the provider if omitted.
		_ = s.db.QueryRowContext(ctx, `
			SELECT id FROM provider_channels WHERE provider_id = ? AND enabled = 1 ORDER BY created_at ASC LIMIT 1
		`, in.ProviderID).Scan(&channelID)
	}
	if channelID == "" {
		return nil, errors.New("no enabled channel found for provider")
	}

	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(in.ProviderModelID)
	}
	priority := in.Priority
	if priority <= 0 {
		priority = 100
	}
	enabled := 1
	if in.Enabled != nil && !*in.Enabled {
		enabled = 0
	}
	schemaStr := string(in.ParamSchema)
	if strings.TrimSpace(schemaStr) == "" || !json.Valid(in.ParamSchema) {
		schemaStr = "{}"
	}

	id := "mdl_" + uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO models (
			id, display_name, provider_id, channel_id, provider_model_id, modality,
			capabilities_json, param_schema_json, priority, price_input_per_1m,
			price_output_per_1m, enabled, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, '[]', ?, ?, ?, ?, ?, ?, ?)
	`, id, displayName, in.ProviderID, channelID, strings.TrimSpace(in.ProviderModelID),
		modality, schemaStr, priority, in.PriceInputPer1M, in.PriceOutputPer1M, enabled, now, now)
	if err != nil {
		return nil, fmt.Errorf("insert model: %w", err)
	}
	return s.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, in ModelInput) (*Model, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = existing.DisplayName
	}
	providerModelID := strings.TrimSpace(in.ProviderModelID)
	if providerModelID == "" {
		providerModelID = existing.ProviderModelID
	}
	modality := normalizeModality(in.Modality)
	if modality == "" {
		modality = existing.Modality
	}
	priority := in.Priority
	if priority <= 0 {
		priority = existing.Priority
	}
	enabled := 1
	if in.Enabled != nil {
		if !*in.Enabled {
			enabled = 0
		}
	} else if !existing.Enabled {
		enabled = 0
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx, `
		UPDATE models
		SET display_name = ?, provider_model_id = ?, modality = ?, priority = ?,
		    price_input_per_1m = ?, price_output_per_1m = ?, enabled = ?, updated_at = ?
		WHERE id = ?
	`, displayName, providerModelID, modality, priority, in.PriceInputPer1M, in.PriceOutputPer1M, enabled, now, id)
	if err != nil {
		return nil, fmt.Errorf("update model: %w", err)
	}
	return s.Get(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// FindPricing returns optional per-1M token pricing for a provider+model pair if registered.
func (s *Service) FindPricing(ctx context.Context, providerID, providerModelID string) (inputPer1M, outputPer1M float64, found bool) {
	err := s.db.QueryRowContext(ctx, `
		SELECT price_input_per_1m, price_output_per_1m
		FROM models
		WHERE provider_id = ? AND provider_model_id = ?
		ORDER BY priority ASC LIMIT 1
	`, providerID, providerModelID).Scan(&inputPer1M, &outputPer1M)
	if err != nil {
		return 0, 0, false
	}
	return inputPer1M, outputPer1M, inputPer1M > 0 || outputPer1M > 0
}

func normalizeModality(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "text", "image", "audio", "video":
		return strings.ToLower(strings.TrimSpace(m))
	default:
		return ""
	}
}
