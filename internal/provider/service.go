package provider

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/google/uuid"
)

var (
	ErrNotFound        = errors.New("provider not found")
	ErrChannelNotFound = errors.New("provider channel not found")
)

// Channel represents a protocol-specific endpoint configuration under a provider.
type Channel struct {
	ID              string            `json:"id"`
	ProviderID      string            `json:"providerId"`
	ProtocolType    string            `json:"protocolType"`
	BaseURLOverride string            `json:"baseUrlOverride"`
	BaseURLMode     protocol.URLMode  `json:"baseUrlMode"`
	HasCredential   bool              `json:"hasCredential"`
	CredentialHint  string            `json:"credentialHint"`
	Headers         map[string]string `json:"headers"`
	TimeoutMs       int               `json:"timeoutMs"`
	MaxConcurrency  int               `json:"maxConcurrency"`
	Enabled         bool              `json:"enabled"`
	FinalURL        string            `json:"finalUrl"`
	CreatedAt       string            `json:"createdAt"`
	UpdatedAt       string            `json:"updatedAt"`
}

// Provider represents a user-configured AI model vendor or gateway.
type Provider struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	BaseURL        string    `json:"baseUrl"`
	HasCredential  bool      `json:"hasCredential"`
	CredentialHint string    `json:"credentialHint"`
	Enabled        bool      `json:"enabled"`
	Channels       []Channel `json:"channels"`
	CreatedAt      string    `json:"createdAt"`
	UpdatedAt      string    `json:"updatedAt"`
}

// ChannelInput is used when creating or updating a provider channel.
type ChannelInput struct {
	ID              string            `json:"id,omitempty"`
	ProtocolType    string            `json:"protocolType"`
	BaseURLOverride string            `json:"baseUrlOverride"`
	BaseURLMode     protocol.URLMode  `json:"baseUrlMode"`
	APIKey          string            `json:"apiKey,omitempty"`
	Headers         map[string]string `json:"headers,omitempty"`
	TimeoutMs       int               `json:"timeoutMs,omitempty"`
	MaxConcurrency  int               `json:"maxConcurrency,omitempty"`
	Enabled         *bool             `json:"enabled,omitempty"`
}

// ProviderInput is used when creating or updating a provider.
type ProviderInput struct {
	Name     string         `json:"name"`
	BaseURL  string         `json:"baseUrl"`
	APIKey   string         `json:"apiKey,omitempty"`
	Enabled  *bool          `json:"enabled,omitempty"`
	Channels []ChannelInput `json:"channels,omitempty"`
}

// Service manages providers, channels, and encrypted credentials.
type Service struct {
	db    *sql.DB
	creds *credential.Store
}

func NewService(db *sql.DB, creds *credential.Store) *Service {
	return &Service{db: db, creds: creds}
}

// List returns all providers with their channels and safe credential hints.
func (s *Service) List(ctx context.Context) ([]Provider, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, base_url, credential_ref, enabled, created_at, updated_at
		FROM providers
		ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list providers: %w", err)
	}

	type rawProv struct {
		provider Provider
		credRef  string
	}
	rawList := make([]rawProv, 0)
	for rows.Next() {
		var p Provider
		var credRef string
		var enabledInt int
		if err := rows.Scan(&p.ID, &p.Name, &p.BaseURL, &credRef, &enabledInt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan provider: %w", err)
		}
		p.Enabled = enabledInt != 0
		rawList = append(rawList, rawProv{provider: p, credRef: credRef})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	// Close cursor BEFORE issuing secondary queries so MaxOpenConns(1) SQLite never deadlocks.
	_ = rows.Close()

	providers := make([]Provider, 0, len(rawList))
	for _, item := range rawList {
		p := item.provider
		if item.credRef != "" {
			if hint, ok, err := s.creds.Hint(ctx, item.credRef); err == nil && ok {
				p.HasCredential = true
				p.CredentialHint = hint
			}
		}
		channels, err := s.listChannels(ctx, p.ID, p.BaseURL)
		if err != nil {
			return nil, err
		}
		p.Channels = channels
		providers = append(providers, p)
	}
	return providers, nil
}

// Get fetches a single provider by ID.
func (s *Service) Get(ctx context.Context, id string) (*Provider, error) {
	var p Provider
	var credRef string
	var enabledInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, base_url, credential_ref, enabled, created_at, updated_at
		FROM providers WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.BaseURL, &credRef, &enabledInt, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get provider: %w", err)
	}
	p.Enabled = enabledInt != 0
	if hint, ok, err := s.creds.Hint(ctx, credRef); err == nil && ok {
		p.HasCredential = true
		p.CredentialHint = hint
	}
	channels, err := s.listChannels(ctx, p.ID, p.BaseURL)
	if err != nil {
		return nil, err
	}
	p.Channels = channels
	return &p, nil
}

// Create inserts a new provider, stores its encrypted API key, and creates channels.
func (s *Service) Create(ctx context.Context, in ProviderInput) (*Provider, error) {
	name := strings.TrimSpace(in.Name)
	baseURL := strings.TrimSpace(in.BaseURL)
	if name == "" {
		return nil, errors.New("provider name is required")
	}
	if baseURL == "" {
		return nil, errors.New("baseUrl is required")
	}
	if _, err := protocol.BuildEndpointURL(baseURL, protocol.ModeRoot, protocol.OpenAIChatEndpoint); err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	providerID := "prov_" + uuid.NewString()
	enabled := 1
	if in.Enabled != nil && !*in.Enabled {
		enabled = 0
	}

	credRef := ""
	if strings.TrimSpace(in.APIKey) != "" {
		var err error
		credRef, _, err = s.creds.Put(ctx, "", in.APIKey)
		if err != nil {
			return nil, err
		}
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO providers (id, name, base_url, credential_ref, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, providerID, name, baseURL, credRef, enabled, now, now)
	if err != nil {
		return nil, fmt.Errorf("insert provider: %w", err)
	}

	channels := in.Channels
	if len(channels) == 0 {
		channels = []ChannelInput{{
			ProtocolType: "openai.chat",
			BaseURLMode:  protocol.ModeRoot,
		}}
	}
	for _, ch := range channels {
		if err := s.upsertChannel(ctx, providerID, ch, now); err != nil {
			return nil, err
		}
	}

	return s.Get(ctx, providerID)
}

// Update modifies a provider, optionally rotating its API key and updating channels.
func (s *Service) Update(ctx context.Context, id string, in ProviderInput) (*Provider, error) {
	var existingCredRef string
	err := s.db.QueryRowContext(ctx, `SELECT credential_ref FROM providers WHERE id = ?`, id).Scan(&existingCredRef)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.Name)
	baseURL := strings.TrimSpace(in.BaseURL)
	if name == "" || baseURL == "" {
		return nil, errors.New("provider name and baseUrl are required")
	}
	if _, err := protocol.BuildEndpointURL(baseURL, protocol.ModeRoot, protocol.OpenAIChatEndpoint); err != nil {
		return nil, err
	}

	credRef := existingCredRef
	if strings.TrimSpace(in.APIKey) != "" {
		credRef, _, err = s.creds.Put(ctx, existingCredRef, in.APIKey)
		if err != nil {
			return nil, err
		}
	}

	enabled := 1
	if in.Enabled != nil && !*in.Enabled {
		enabled = 0
	}
	now := time.Now().UTC().Format(time.RFC3339)

	_, err = s.db.ExecContext(ctx, `
		UPDATE providers SET name = ?, base_url = ?, credential_ref = ?, enabled = ?, updated_at = ?
		WHERE id = ?
	`, name, baseURL, credRef, enabled, now, id)
	if err != nil {
		return nil, fmt.Errorf("update provider: %w", err)
	}

	if len(in.Channels) > 0 {
		for _, ch := range in.Channels {
			if err := s.upsertChannel(ctx, id, ch, now); err != nil {
				return nil, err
			}
		}
	}

	return s.Get(ctx, id)
}

// Delete removes a provider, its channels (cascade), and its stored credential.
func (s *Service) Delete(ctx context.Context, id string) error {
	var credRef string
	err := s.db.QueryRowContext(ctx, `SELECT credential_ref FROM providers WHERE id = ?`, id).Scan(&credRef)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if _, err := s.db.ExecContext(ctx, `DELETE FROM providers WHERE id = ?`, id); err != nil {
		return err
	}
	_ = s.creds.Delete(ctx, credRef)
	return nil
}

// ResolveChannelConfig resolves the decrypted connection config for outbound execution.
func (s *Service) ResolveChannelConfig(ctx context.Context, providerID, channelID string) (protocol.ChannelConfig, string, error) {
	return s.ResolveChannelByProtocol(ctx, providerID, channelID, "")
}

// ResolveChannelByProtocol resolves a specific channel or selects the enabled channel matching protocolType.
func (s *Service) ResolveChannelByProtocol(ctx context.Context, providerID, channelID, protocolType string) (protocol.ChannelConfig, string, error) {
	_, cfg, protoType, err := s.ResolveChannelWithID(ctx, providerID, channelID, protocolType)
	return cfg, protoType, err
}

// ResolveChannelWithID resolves a specific channel (or matching protocolType) and returns
// the concrete resolved channel ID alongside the decrypted ChannelConfig and protocol type.
func (s *Service) ResolveChannelWithID(ctx context.Context, providerID, channelID, protocolType string) (string, protocol.ChannelConfig, string, error) {
	var baseURL, provCredRef string
	var provEnabled int
	err := s.db.QueryRowContext(ctx, `
		SELECT base_url, credential_ref, enabled FROM providers WHERE id = ?
	`, providerID).Scan(&baseURL, &provCredRef, &provEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return "", protocol.ChannelConfig{}, "", ErrNotFound
	}
	if err != nil {
		return "", protocol.ChannelConfig{}, "", err
	}
	if provEnabled == 0 {
		return "", protocol.ChannelConfig{}, "", errors.New("provider is disabled")
	}

	var resolvedChID, protoType, urlOverride, urlMode, chCredRef, headersJSON string
	var timeoutMs, chEnabled int
	if channelID != "" {
		err = s.db.QueryRowContext(ctx, `
			SELECT id, protocol_type, base_url_override, base_url_mode, credential_ref_override, headers_json, timeout_ms, enabled
			FROM provider_channels WHERE id = ? AND provider_id = ?
		`, channelID, providerID).Scan(&resolvedChID, &protoType, &urlOverride, &urlMode, &chCredRef, &headersJSON, &timeoutMs, &chEnabled)
	} else if protocolType != "" {
		err = s.db.QueryRowContext(ctx, `
			SELECT id, protocol_type, base_url_override, base_url_mode, credential_ref_override, headers_json, timeout_ms, enabled
			FROM provider_channels WHERE provider_id = ? AND protocol_type = ? AND enabled = 1 ORDER BY created_at ASC LIMIT 1
		`, providerID, protocolType).Scan(&resolvedChID, &protoType, &urlOverride, &urlMode, &chCredRef, &headersJSON, &timeoutMs, &chEnabled)
		if errors.Is(err, sql.ErrNoRows) {
			// Fallback to first enabled channel's base URL mode if user configured a unified OpenAI-compatible gateway.
			err = s.db.QueryRowContext(ctx, `
				SELECT id, protocol_type, base_url_override, base_url_mode, credential_ref_override, headers_json, timeout_ms, enabled
				FROM provider_channels WHERE provider_id = ? AND enabled = 1 ORDER BY created_at ASC LIMIT 1
			`, providerID).Scan(&resolvedChID, &protoType, &urlOverride, &urlMode, &chCredRef, &headersJSON, &timeoutMs, &chEnabled)
		}
	} else {
		err = s.db.QueryRowContext(ctx, `
			SELECT id, protocol_type, base_url_override, base_url_mode, credential_ref_override, headers_json, timeout_ms, enabled
			FROM provider_channels WHERE provider_id = ? AND enabled = 1 ORDER BY created_at ASC LIMIT 1
		`, providerID).Scan(&resolvedChID, &protoType, &urlOverride, &urlMode, &chCredRef, &headersJSON, &timeoutMs, &chEnabled)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", protocol.ChannelConfig{}, "", ErrChannelNotFound
	}
	if err != nil {
		return "", protocol.ChannelConfig{}, "", err
	}
	if chEnabled == 0 {
		return "", protocol.ChannelConfig{}, "", errors.New("provider channel is disabled")
	}

	effectiveURL := baseURL
	if strings.TrimSpace(urlOverride) != "" {
		effectiveURL = urlOverride
	}

	effectiveCredRef := provCredRef
	if strings.TrimSpace(chCredRef) != "" {
		effectiveCredRef = chCredRef
	}

	apiKey := ""
	if effectiveCredRef != "" {
		apiKey, err = s.creds.Get(ctx, effectiveCredRef)
		if err != nil && !errors.Is(err, credential.ErrNotFound) {
			return "", protocol.ChannelConfig{}, "", err
		}
	}

	headers := map[string]string{}
	_ = json.Unmarshal([]byte(headersJSON), &headers)

	return resolvedChID, protocol.ChannelConfig{
		BaseURL:     effectiveURL,
		BaseURLMode: protocol.URLMode(urlMode),
		APIKey:      apiKey,
		Headers:     headers,
		TimeoutMs:   timeoutMs,
	}, protoType, nil
}

func (s *Service) upsertChannel(ctx context.Context, providerID string, ch ChannelInput, now string) error {
	chID := strings.TrimSpace(ch.ID)
	if chID == "" {
		chID = "chan_" + uuid.NewString()
	}
	protoType := strings.TrimSpace(ch.ProtocolType)
	if protoType == "" {
		protoType = "openai.chat"
	}
	mode := ch.BaseURLMode
	if mode == "" {
		mode = protocol.ModeRoot
	}
	timeoutMs := ch.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = 120000
	}
	maxConc := ch.MaxConcurrency
	if maxConc <= 0 {
		maxConc = 4
	}
	enabled := 1
	if ch.Enabled != nil && !*ch.Enabled {
		enabled = 0
	}

	headersBytes, _ := json.Marshal(ch.Headers)
	if len(headersBytes) == 0 || string(headersBytes) == "null" {
		headersBytes = []byte("{}")
	}

	var existingCredRef string
	_ = s.db.QueryRowContext(ctx, `SELECT credential_ref_override FROM provider_channels WHERE id = ?`, chID).Scan(&existingCredRef)
	credRef := existingCredRef
	if strings.TrimSpace(ch.APIKey) != "" {
		var err error
		credRef, _, err = s.creds.Put(ctx, existingCredRef, ch.APIKey)
		if err != nil {
			return err
		}
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO provider_channels (
			id, provider_id, protocol_type, base_url_override, base_url_mode,
			credential_ref_override, headers_json, timeout_ms, max_concurrency, enabled,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			protocol_type = excluded.protocol_type,
			base_url_override = excluded.base_url_override,
			base_url_mode = excluded.base_url_mode,
			credential_ref_override = excluded.credential_ref_override,
			headers_json = excluded.headers_json,
			timeout_ms = excluded.timeout_ms,
			max_concurrency = excluded.max_concurrency,
			enabled = excluded.enabled,
			updated_at = excluded.updated_at
	`, chID, providerID, protoType, strings.TrimSpace(ch.BaseURLOverride), string(mode),
		credRef, string(headersBytes), timeoutMs, maxConc, enabled, now, now)
	return err
}

func (s *Service) listChannels(ctx context.Context, providerID, defaultBaseURL string) ([]Channel, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, provider_id, protocol_type, base_url_override, base_url_mode,
		       credential_ref_override, headers_json, timeout_ms, max_concurrency, enabled,
		       created_at, updated_at
		FROM provider_channels
		WHERE provider_id = ?
		ORDER BY created_at ASC
	`, providerID)
	if err != nil {
		return nil, fmt.Errorf("list channels: %w", err)
	}

	type rawChan struct {
		ch      Channel
		credRef string
	}
	rawList := make([]rawChan, 0)
	for rows.Next() {
		var ch Channel
		var modeStr, credRef, headersStr string
		var enabledInt int
		if err := rows.Scan(
			&ch.ID, &ch.ProviderID, &ch.ProtocolType, &ch.BaseURLOverride, &modeStr,
			&credRef, &headersStr, &ch.TimeoutMs, &ch.MaxConcurrency, &enabledInt,
			&ch.CreatedAt, &ch.UpdatedAt,
		); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("scan channel: %w", err)
		}
		ch.BaseURLMode = protocol.URLMode(modeStr)
		ch.Enabled = enabledInt != 0
		ch.Headers = map[string]string{}
		_ = json.Unmarshal([]byte(headersStr), &ch.Headers)

		effectiveBase := defaultBaseURL
		if strings.TrimSpace(ch.BaseURLOverride) != "" {
			effectiveBase = ch.BaseURLOverride
		}
		if finalURL, err := protocol.BuildEndpointURL(effectiveBase, ch.BaseURLMode, protocol.EndpointSpecForProtocol(ch.ProtocolType)); err == nil {
			ch.FinalURL = finalURL
		}

		rawList = append(rawList, rawChan{ch: ch, credRef: credRef})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	// Close cursor BEFORE issuing credential hint queries so MaxOpenConns(1) SQLite never deadlocks.
	_ = rows.Close()

	channels := make([]Channel, 0, len(rawList))
	for _, item := range rawList {
		ch := item.ch
		if item.credRef != "" {
			if hint, ok, err := s.creds.Hint(ctx, item.credRef); err == nil && ok {
				ch.HasCredential = true
				ch.CredentialHint = hint
			}
		}
		channels = append(channels, ch)
	}
	return channels, nil
}
