package knowledge

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("knowledge candidate not found")

type Candidate struct {
	ID               string `json:"id"`
	Kind             string `json:"kind"`
	Title            string `json:"title"`
	Summary          string `json:"summary"`
	Content          string `json:"content"`
	SourceURL        string `json:"sourceUrl"`
	SourceLicense    string `json:"sourceLicense"`
	ExtractionMethod string `json:"extractionMethod"`
	Status           string `json:"status"`
	Version          int    `json:"version"`
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
	ReviewedAt       string `json:"reviewedAt"`
}

type Input struct {
	Kind, Title, Summary, Content, SourceURL, SourceLicense, ExtractionMethod string
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Create(ctx context.Context, in Input) (Candidate, error) {
	if !validKind(in.Kind) || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Content) == "" {
		return Candidate{}, errors.New("kind, title, and content are required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	id := "mkc_" + uuid.NewString()
	_, err := s.db.ExecContext(ctx, `INSERT INTO motion_knowledge_candidates
		(id, kind, title, summary, content, source_url, source_license, extraction_method, status, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'pending', 1, ?, ?)`, id, in.Kind, strings.TrimSpace(in.Title), in.Summary, in.Content, in.SourceURL, in.SourceLicense, in.ExtractionMethod, now, now)
	if err != nil {
		return Candidate{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) List(ctx context.Context, status string) ([]Candidate, error) {
	query := `SELECT id, kind, title, summary, content, source_url, source_license, extraction_method, status, version, created_at, updated_at, reviewed_at FROM motion_knowledge_candidates`
	args := []any{}
	if status != "" {
		query += ` WHERE status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY updated_at DESC`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Candidate{}
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.ID, &c.Kind, &c.Title, &c.Summary, &c.Content, &c.SourceURL, &c.SourceLicense, &c.ExtractionMethod, &c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt, &c.ReviewedAt); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (Candidate, error) {
	var c Candidate
	err := s.db.QueryRowContext(ctx, `SELECT id, kind, title, summary, content, source_url, source_license, extraction_method, status, version, created_at, updated_at, reviewed_at FROM motion_knowledge_candidates WHERE id = ?`, id).Scan(&c.ID, &c.Kind, &c.Title, &c.Summary, &c.Content, &c.SourceURL, &c.SourceLicense, &c.ExtractionMethod, &c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt, &c.ReviewedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Candidate{}, ErrNotFound
	}
	return c, err
}

func (s *Store) SetStatus(ctx context.Context, id, status string) (Candidate, error) {
	if status != "approved" && status != "rejected" && status != "disabled" && status != "pending" {
		return Candidate{}, errors.New("invalid candidate status")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `UPDATE motion_knowledge_candidates SET status = ?, reviewed_at = ?, updated_at = ?, version = version + 1 WHERE id = ?`, status, now, now, id)
	if err != nil {
		return Candidate{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Candidate{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

func (s *Store) Rollback(ctx context.Context, id string) (Candidate, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `UPDATE motion_knowledge_candidates SET status = 'pending', reviewed_at = '', updated_at = ?, version = version + 1 WHERE id = ?`, now, id)
	if err != nil {
		return Candidate{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Candidate{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

func validKind(k string) bool {
	return k == "knowledge" || k == "skill" || k == "primitive" || k == "case"
}
