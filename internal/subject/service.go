package subject

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("subject not found")

// Subject represents a reusable character, product, or visual style card for cross-shot consistency.
type Subject struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // character | product | style
	Description string `json:"description"`
	AssetID     string `json:"assetId,omitempty"`
	AssetURL    string `json:"assetUrl,omitempty"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type Input struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
	AssetID     string `json:"assetId"`
}

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func normalizeKind(k string) string {
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "product":
		return "product"
	case "style":
		return "style"
	default:
		return "character"
	}
}

func (s *Service) List(ctx context.Context) ([]Subject, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, kind, description, asset_id, created_at, updated_at
		FROM subjects
		ORDER BY updated_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list subjects: %w", err)
	}
	defer rows.Close()

	items := make([]Subject, 0)
	for rows.Next() {
		var sub Subject
		if err := rows.Scan(
			&sub.ID, &sub.Name, &sub.Kind, &sub.Description, &sub.AssetID, &sub.CreatedAt, &sub.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan subject: %w", err)
		}
		if sub.AssetID != "" {
			sub.AssetURL = "/api/v1/assets/" + sub.AssetID + "/content"
		}
		items = append(items, sub)
	}
	return items, rows.Err()
}

func (s *Service) Create(ctx context.Context, in Input) (*Subject, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("subject name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	sub := &Subject{
		ID:          "sub_" + uuid.NewString(),
		Name:        name,
		Kind:        normalizeKind(in.Kind),
		Description: strings.TrimSpace(in.Description),
		AssetID:     strings.TrimSpace(in.AssetID),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if sub.AssetID != "" {
		sub.AssetURL = "/api/v1/assets/" + sub.AssetID + "/content"
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO subjects (id, name, kind, description, asset_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, sub.ID, sub.Name, sub.Kind, sub.Description, sub.AssetID, sub.CreatedAt, sub.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create subject: %w", err)
	}
	return sub, nil
}

func (s *Service) Update(ctx context.Context, id string, in Input) (*Subject, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("subject name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	kind := normalizeKind(in.Kind)
	desc := strings.TrimSpace(in.Description)
	assetID := strings.TrimSpace(in.AssetID)

	res, err := s.db.ExecContext(ctx, `
		UPDATE subjects
		SET name = ?, kind = ?, description = ?, asset_id = ?, updated_at = ?
		WHERE id = ?
	`, name, kind, desc, assetID, now, id)
	if err != nil {
		return nil, fmt.Errorf("update subject: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	sub := &Subject{
		ID:          id,
		Name:        name,
		Kind:        kind,
		Description: desc,
		AssetID:     assetID,
		UpdatedAt:   now,
	}
	if sub.AssetID != "" {
		sub.AssetURL = "/api/v1/assets/" + sub.AssetID + "/content"
	}
	return sub, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM subjects WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete subject: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
