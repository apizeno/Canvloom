package knowledge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("knowledge candidate not found")

type Candidate struct {
	ID               string   `json:"id"`
	Kind             string   `json:"kind"`
	Title            string   `json:"title"`
	Summary          string   `json:"summary"`
	Content          string   `json:"content"`
	Tags             []string `json:"tags"`
	Language         string   `json:"language"`
	Topic            string   `json:"topic"`
	ApplicableTasks  []string `json:"applicableTasks"`
	ApplicableStyles []string `json:"applicableStyles"`
	SourceURL        string   `json:"sourceUrl"`
	SourceLicense    string   `json:"sourceLicense"`
	ExtractionMethod string   `json:"extractionMethod"`
	Status           string   `json:"status"`
	Version          int      `json:"version"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
	ReviewedAt       string   `json:"reviewedAt"`
}

type Input struct {
	Kind             string   `json:"kind"`
	Title            string   `json:"title"`
	Summary          string   `json:"summary"`
	Content          string   `json:"content"`
	Tags             []string `json:"tags"`
	Language         string   `json:"language"`
	Topic            string   `json:"topic"`
	ApplicableTasks  []string `json:"applicableTasks"`
	ApplicableStyles []string `json:"applicableStyles"`
	SourceURL        string   `json:"sourceUrl"`
	SourceLicense    string   `json:"sourceLicense"`
	ExtractionMethod string   `json:"extractionMethod"`
}

type MetadataUpdate struct {
	Summary          *string  `json:"summary,omitempty"`
	Tags             []string `json:"tags,omitempty"`
	Language         *string  `json:"language,omitempty"`
	Topic            *string  `json:"topic,omitempty"`
	ApplicableTasks  []string `json:"applicableTasks,omitempty"`
	ApplicableStyles []string `json:"applicableStyles,omitempty"`
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Create(ctx context.Context, in Input) (Candidate, error) {
	if !validKind(in.Kind) || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Content) == "" {
		return Candidate{}, errors.New("kind, title, and content are required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	id := "mkc_" + uuid.NewString()
	topic := strings.TrimSpace(in.Topic)
	if topic == "" {
		topic = "external-knowledge"
	}
	lang := normalizeLang(in.Language)
	tagsJSON := encodeStringSlice(normalizeStringSlice(in.Tags))
	tasksJSON := encodeStringSlice(normalizeStringSlice(in.ApplicableTasks))
	stylesJSON := encodeStringSlice(normalizeStringSlice(in.ApplicableStyles))

	_, err := s.db.ExecContext(ctx, `INSERT INTO motion_knowledge_candidates
		(id, kind, title, summary, content, tags, language, topic, applicable_tasks, applicable_styles,
		 source_url, source_license, extraction_method, status, version, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', 1, ?, ?)`,
		id, in.Kind, strings.TrimSpace(in.Title), strings.TrimSpace(in.Summary), in.Content,
		tagsJSON, lang, topic, tasksJSON, stylesJSON,
		strings.TrimSpace(in.SourceURL), strings.TrimSpace(in.SourceLicense), strings.TrimSpace(in.ExtractionMethod),
		now, now,
	)
	if err != nil {
		return Candidate{}, err
	}
	return s.Get(ctx, id)
}

func (s *Store) UpdateMetadata(ctx context.Context, id string, upd MetadataUpdate) (Candidate, error) {
	existing, err := s.Get(ctx, id)
	if err != nil {
		return Candidate{}, err
	}
	summary := existing.Summary
	if upd.Summary != nil {
		summary = strings.TrimSpace(*upd.Summary)
	}
	tags := existing.Tags
	if upd.Tags != nil {
		tags = normalizeStringSlice(upd.Tags)
	}
	lang := existing.Language
	if upd.Language != nil {
		lang = normalizeLang(*upd.Language)
	}
	topic := existing.Topic
	if upd.Topic != nil {
		if t := strings.TrimSpace(*upd.Topic); t != "" {
			topic = t
		}
	}
	tasks := existing.ApplicableTasks
	if upd.ApplicableTasks != nil {
		tasks = normalizeStringSlice(upd.ApplicableTasks)
	}
	styles := existing.ApplicableStyles
	if upd.ApplicableStyles != nil {
		styles = normalizeStringSlice(upd.ApplicableStyles)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `UPDATE motion_knowledge_candidates
		SET summary = ?, tags = ?, language = ?, topic = ?, applicable_tasks = ?, applicable_styles = ?, updated_at = ?, version = version + 1
		WHERE id = ?`,
		summary, encodeStringSlice(tags), lang, topic, encodeStringSlice(tasks), encodeStringSlice(styles), now, id,
	)
	if err != nil {
		return Candidate{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Candidate{}, ErrNotFound
	}
	return s.Get(ctx, id)
}

func (s *Store) List(ctx context.Context, status string) ([]Candidate, error) {
	query := `SELECT id, kind, title, summary, content, tags, language, topic, applicable_tasks, applicable_styles, source_url, source_license, extraction_method, status, version, created_at, updated_at, reviewed_at FROM motion_knowledge_candidates`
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
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *Store) Get(ctx context.Context, id string) (Candidate, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, kind, title, summary, content, tags, language, topic, applicable_tasks, applicable_styles, source_url, source_license, extraction_method, status, version, created_at, updated_at, reviewed_at FROM motion_knowledge_candidates WHERE id = ?`, id)
	c, err := scanCandidate(row)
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

type rowScanner interface {
	Scan(dest ...any) error
}

func scanCandidate(sc rowScanner) (Candidate, error) {
	var c Candidate
	var tagsRaw, tasksRaw, stylesRaw string
	err := sc.Scan(
		&c.ID, &c.Kind, &c.Title, &c.Summary, &c.Content,
		&tagsRaw, &c.Language, &c.Topic, &tasksRaw, &stylesRaw,
		&c.SourceURL, &c.SourceLicense, &c.ExtractionMethod,
		&c.Status, &c.Version, &c.CreatedAt, &c.UpdatedAt, &c.ReviewedAt,
	)
	if err != nil {
		return Candidate{}, err
	}
	c.Tags = decodeStringSlice(tagsRaw)
	c.ApplicableTasks = decodeStringSlice(tasksRaw)
	c.ApplicableStyles = decodeStringSlice(stylesRaw)
	if strings.TrimSpace(c.Topic) == "" {
		c.Topic = "external-knowledge"
	}
	return c, nil
}

func normalizeStringSlice(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		clean := strings.TrimSpace(s)
		if clean == "" {
			continue
		}
		key := strings.ToLower(clean)
		if !seen[key] {
			seen[key] = true
			out = append(out, clean)
		}
	}
	return out
}

func normalizeLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "zh", "zh-cn", "cn":
		return "zh"
	case "en", "en-us":
		return "en"
	case "bilingual", "both", "zh-en":
		return "bilingual"
	default:
		return ""
	}
}

func encodeStringSlice(items []string) string {
	if items == nil {
		items = []string{}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeStringSlice(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	if out == nil {
		return []string{}
	}
	return out
}

func validKind(k string) bool {
	return k == "knowledge" || k == "skill" || k == "primitive" || k == "case"
}
