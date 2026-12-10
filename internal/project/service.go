package project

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

var (
	ErrNotFound        = errors.New("project not found")
	ErrVersionConflict = errors.New("canvas version conflict")
)

const defaultCanvasJSON = `{
  "schemaVersion": "0.1",
  "nodes": [
    {
      "id": "node-text-1",
      "type": "textGen",
      "position": { "x": 140, "y": 140 },
      "data": {
        "label": "",
        "modality": "text",
        "model": "",
        "systemPrompt": "",
        "prompt": "",
        "temperatureEnabled": false,
        "temperature": 0.7,
        "output": ""
      }
    },
    {
      "id": "node-image-1",
      "type": "imageGen",
      "position": { "x": 560, "y": 100 },
      "data": {
        "label": "",
        "modality": "image",
        "model": "",
        "prompt": "",
        "size": "",
        "assetId": "",
        "assetUrl": ""
      }
    },
    {
      "id": "node-video-1",
      "type": "videoGen",
      "position": { "x": 560, "y": 310 },
      "data": {
        "label": "",
        "modality": "video",
        "model": "",
        "prompt": "",
        "aspectRatio": "",
        "durationSec": 0,
        "assetId": "",
        "assetUrl": ""
      }
    }
  ],
  "edges": [
    { "id": "e-text-image", "source": "node-text-1", "target": "node-image-1", "animated": true },
    { "id": "e-text-video", "source": "node-text-1", "target": "node-video-1", "animated": true }
  ],
  "viewport": { "x": 0, "y": 0, "zoom": 1 }
}`

// Project represents a Canvloom workspace with its serialized canvas state.
type Project struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	CanvasVersion int             `json:"canvasVersion"`
	Canvas        json.RawMessage `json:"canvas"`
	CreatedAt     string          `json:"createdAt"`
	UpdatedAt     string          `json:"updatedAt"`
}

// Service manages projects and canvas persistence.
type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// List returns all projects ordered by updated_at desc. If none exist, it seeds a starter project.
func (s *Service) List(ctx context.Context) ([]Project, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, description, canvas_version, canvas_json, created_at, updated_at
		FROM projects
		ORDER BY updated_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		var canvasStr string
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CanvasVersion, &canvasStr, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		p.Canvas = json.RawMessage(canvasStr)
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(projects) == 0 {
		created, err := s.Create(ctx, "Untitled Canvas", "Starter multimodal workspace", json.RawMessage(defaultCanvasJSON))
		if err != nil {
			return nil, err
		}
		projects = append(projects, *created)
	}

	return projects, nil
}

// Get fetches a single project by ID.
func (s *Service) Get(ctx context.Context, id string) (*Project, error) {
	var p Project
	var canvasStr string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, description, canvas_version, canvas_json, created_at, updated_at
		FROM projects WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.Description, &p.CanvasVersion, &canvasStr, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get project: %w", err)
	}
	p.Canvas = json.RawMessage(canvasStr)
	return &p, nil
}

// Create creates a new project.
func (s *Service) Create(ctx context.Context, name, description string, initialCanvas json.RawMessage) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Untitled Canvas"
	}
	canvasStr := string(initialCanvas)
	if strings.TrimSpace(canvasStr) == "" {
		canvasStr = `{"schemaVersion":"0.1","nodes":[],"edges":[],"viewport":{"x":0,"y":0,"zoom":1}}`
	}

	now := time.Now().UTC().Format(time.RFC3339)
	p := &Project{
		ID:            "proj_" + uuid.NewString(),
		Name:          name,
		Description:   strings.TrimSpace(description),
		CanvasVersion: 1,
		Canvas:        json.RawMessage(canvasStr),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO projects (id, name, description, canvas_version, canvas_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, p.ID, p.Name, p.Description, p.CanvasVersion, canvasStr, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert project: %w", err)
	}
	return p, nil
}

// Rename updates project metadata.
func (s *Service) Rename(ctx context.Context, id, name, description string) (*Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("project name cannot be empty")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `
		UPDATE projects SET name = ?, description = ?, updated_at = ? WHERE id = ?
	`, name, strings.TrimSpace(description), now, id)
	if err != nil {
		return nil, fmt.Errorf("rename project: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.Get(ctx, id)
}

// SaveCanvas persists canvas JSON with optimistic concurrency control.
func (s *Service) SaveCanvas(ctx context.Context, id string, expectedVersion int, canvas json.RawMessage) (*Project, error) {
	if !json.Valid(canvas) {
		return nil, errors.New("invalid canvas JSON")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	var res sql.Result
	var err error

	if expectedVersion > 0 {
		res, err = s.db.ExecContext(ctx, `
			UPDATE projects
			SET canvas_json = ?, canvas_version = canvas_version + 1, updated_at = ?
			WHERE id = ? AND canvas_version = ?
		`, string(canvas), now, id, expectedVersion)
	} else {
		res, err = s.db.ExecContext(ctx, `
			UPDATE projects
			SET canvas_json = ?, canvas_version = canvas_version + 1, updated_at = ?
			WHERE id = ?
		`, string(canvas), now, id)
	}
	if err != nil {
		return nil, fmt.Errorf("save canvas: %w", err)
	}

	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(ctx, id); errors.Is(getErr, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, ErrVersionConflict
	}

	return s.Get(ctx, id)
}

// Delete removes a project by ID.
func (s *Service) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
