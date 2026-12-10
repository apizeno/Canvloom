package credential

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("credential not found")
)

// Store encrypts and stores API keys using AES-256-GCM with a local master key
// kept outside the SQLite database.
type Store struct {
	db  *sql.DB
	gcm cipher.AEAD
}

// NewStore initializes a credential store using masterKeyEnv (if non-empty) or
// a persisted key file under keyDir.
func NewStore(db *sql.DB, keyDir string, masterKeyEnv string) (*Store, error) {
	key, err := loadOrCreateMasterKey(keyDir, masterKeyEnv)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	return &Store{db: db, gcm: gcm}, nil
}

func loadOrCreateMasterKey(keyDir, masterKeyEnv string) ([]byte, error) {
	if trimmed := strings.TrimSpace(masterKeyEnv); trimmed != "" {
		sum := sha256.Sum256([]byte(trimmed))
		return sum[:], nil
	}

	if keyDir == "" {
		// In-memory / test mode: ephemeral 32-byte key.
		key := make([]byte, 32)
		if _, err := io.ReadFull(rand.Reader, key); err != nil {
			return nil, fmt.Errorf("generate ephemeral master key: %w", err)
		}
		return key, nil
	}

	if err := os.MkdirAll(keyDir, 0o700); err != nil {
		return nil, fmt.Errorf("create key dir: %w", err)
	}
	keyPath := filepath.Join(keyDir, ".master.key")
	if raw, err := os.ReadFile(keyPath); err == nil {
		decoded, decErr := hex.DecodeString(strings.TrimSpace(string(raw)))
		if decErr == nil && len(decoded) == 32 {
			return decoded, nil
		}
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate master key: %w", err)
	}
	if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(key)), 0o600); err != nil {
		return nil, fmt.Errorf("write master key: %w", err)
	}
	return key, nil
}

// MaskSecret returns a safe display hint without exposing the full key.
func MaskSecret(secret string) string {
	s := strings.TrimSpace(secret)
	if s == "" {
		return ""
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "..." + s[len(s)-4:]
}

// Put encrypts and inserts or updates a credential. If id is empty, a new ID is generated.
func (s *Store) Put(ctx context.Context, id, secret string) (string, string, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return "", "", errors.New("secret cannot be empty")
	}
	if id == "" {
		id = "cred_" + uuid.NewString()
	}

	nonce := make([]byte, s.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := s.gcm.Seal(nil, nonce, []byte(secret), []byte(id))
	hint := MaskSecret(secret)
	now := time.Now().UTC().Format(time.RFC3339)

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO credentials (id, ciphertext, nonce, hint, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			ciphertext = excluded.ciphertext,
			nonce = excluded.nonce,
			hint = excluded.hint,
			updated_at = excluded.updated_at
	`, id, ciphertext, nonce, hint, now, now)
	if err != nil {
		return "", "", fmt.Errorf("store credential: %w", err)
	}

	return id, hint, nil
}

// Get decrypts and returns the plaintext secret for internal server use only.
func (s *Store) Get(ctx context.Context, id string) (string, error) {
	if strings.TrimSpace(id) == "" {
		return "", ErrNotFound
	}
	var ciphertext, nonce []byte
	err := s.db.QueryRowContext(ctx, `SELECT ciphertext, nonce FROM credentials WHERE id = ?`, id).Scan(&ciphertext, &nonce)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("query credential: %w", err)
	}

	plaintext, err := s.gcm.Open(nil, nonce, ciphertext, []byte(id))
	if err != nil {
		return "", fmt.Errorf("decrypt credential: %w", err)
	}
	return string(plaintext), nil
}

// Hint returns the safe masked hint for UI display.
func (s *Store) Hint(ctx context.Context, id string) (string, bool, error) {
	if strings.TrimSpace(id) == "" {
		return "", false, nil
	}
	var hint string
	err := s.db.QueryRowContext(ctx, `SELECT hint FROM credentials WHERE id = ?`, id).Scan(&hint)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query credential hint: %w", err)
	}
	return hint, true, nil
}

// Delete removes a credential by ID.
func (s *Store) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `DELETE FROM credentials WHERE id = ?`, id)
	return err
}
