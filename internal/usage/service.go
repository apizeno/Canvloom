package usage

import (
	"context"
	"database/sql"
	"time"

	"github.com/apizeno/Canvloom/internal/model"
	"github.com/google/uuid"
)

// Record represents a single audited model invocation.
type Record struct {
	ID               string  `json:"id"`
	ProjectID        string  `json:"projectId"`
	NodeID           string  `json:"nodeId"`
	ProviderID       string  `json:"providerId"`
	ProviderName     string  `json:"providerName,omitempty"`
	ChannelID        string  `json:"channelId"`
	ModelID          string  `json:"modelId"`
	Modality         string  `json:"modality"`
	RouteMode        string  `json:"routeMode"`
	Status           string  `json:"status"`
	DurationMs       int64   `json:"durationMs"`
	PromptTokens     int     `json:"promptTokens"`
	CompletionTokens int     `json:"completionTokens"`
	TotalTokens      int     `json:"totalTokens"`
	BillingMode      string  `json:"billingMode"` // actual | estimated | unknown
	EstimatedCostUSD float64 `json:"estimatedCostUsd"`
	Currency         string  `json:"currency"`
	CreatedAt        string  `json:"createdAt"`
}

// Summary aggregates usage metrics across recorded runs.
type Summary struct {
	TotalRequests    int     `json:"totalRequests"`
	SucceededCount   int     `json:"succeededCount"`
	FailedCount      int     `json:"failedCount"`
	TotalTokens      int     `json:"totalTokens"`
	EstimatedCostUSD float64 `json:"estimatedCostUsd"`
	UnknownCostCount int     `json:"unknownCostCount"`
}

// Input holds parameters to log a usage record.
type Input struct {
	ProjectID        string
	NodeID           string
	ProviderID       string
	ChannelID        string
	ModelID          string
	Modality         string
	RouteMode        string
	Status           string
	DurationMs       int64
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// Service persists and queries usage & estimated cost records.
type Service struct {
	db     *sql.DB
	models *model.Service
}

func NewService(db *sql.DB, models *model.Service) *Service {
	return &Service{db: db, models: models}
}

func (s *Service) Log(ctx context.Context, in Input) {
	billingMode := "unknown"
	estimatedCost := 0.0

	if s.models != nil && (in.PromptTokens > 0 || in.CompletionTokens > 0) {
		if inPrice, outPrice, ok := s.models.FindPricing(ctx, in.ProviderID, in.ModelID); ok {
			estimatedCost = (float64(in.PromptTokens)/1_000_000.0)*inPrice +
				(float64(in.CompletionTokens)/1_000_000.0)*outPrice
			billingMode = "estimated"
		}
	}

	if in.RouteMode == "" {
		in.RouteMode = "manual"
	}
	if in.Status == "" {
		in.Status = "succeeded"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.ExecContext(ctx, `
		INSERT INTO usage_records (
			id, project_id, node_id, provider_id, channel_id, model_id, modality,
			route_mode, status, duration_ms, prompt_tokens, completion_tokens,
			total_tokens, billing_mode, estimated_cost_usd, currency, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'USD', ?)
	`, "usg_"+uuid.NewString(), in.ProjectID, in.NodeID, in.ProviderID, in.ChannelID,
		in.ModelID, in.Modality, in.RouteMode, in.Status, in.DurationMs,
		in.PromptTokens, in.CompletionTokens, in.TotalTokens, billingMode, estimatedCost, now)
}

func (s *Service) ListAndSummarize(ctx context.Context, limit int) (Summary, []Record, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	var sum Summary
	_ = s.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'succeeded' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status != 'succeeded' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(total_tokens), 0),
			COALESCE(SUM(estimated_cost_usd), 0),
			COALESCE(SUM(CASE WHEN billing_mode = 'unknown' THEN 1 ELSE 0 END), 0)
		FROM usage_records
	`).Scan(
		&sum.TotalRequests,
		&sum.SucceededCount,
		&sum.FailedCount,
		&sum.TotalTokens,
		&sum.EstimatedCostUSD,
		&sum.UnknownCostCount,
	)

	rows, err := s.db.QueryContext(ctx, `
		SELECT u.id, u.project_id, u.node_id, u.provider_id, COALESCE(p.name, ''), u.channel_id,
		       u.model_id, u.modality, u.route_mode, u.status, u.duration_ms,
		       u.prompt_tokens, u.completion_tokens, u.total_tokens,
		       u.billing_mode, u.estimated_cost_usd, u.currency, u.created_at
		FROM usage_records u
		LEFT JOIN providers p ON p.id = u.provider_id
		ORDER BY u.created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return sum, nil, err
	}
	defer rows.Close()

	records := make([]Record, 0)
	for rows.Next() {
		var r Record
		if err := rows.Scan(
			&r.ID, &r.ProjectID, &r.NodeID, &r.ProviderID, &r.ProviderName, &r.ChannelID,
			&r.ModelID, &r.Modality, &r.RouteMode, &r.Status, &r.DurationMs,
			&r.PromptTokens, &r.CompletionTokens, &r.TotalTokens,
			&r.BillingMode, &r.EstimatedCostUSD, &r.Currency, &r.CreatedAt,
		); err != nil {
			return sum, nil, err
		}
		records = append(records, r)
	}
	return sum, records, rows.Err()
}
