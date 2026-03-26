package checkpoint

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/cloudwego/eino/compose"

	_ "github.com/glebarez/sqlite"
)

// SQLiteStore persists Eino checkpoints in a SQLite file (one row per checkpoint id).
type SQLiteStore struct {
	db *sql.DB
	mu sync.Mutex
}

// OpenSQLite opens or creates a SQLite checkpoint database at path.
func OpenSQLite(path string) (*SQLiteStore, error) {
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("checkpoint mkdir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS eino_checkpoints (
		id TEXT PRIMARY KEY,
		blob BLOB NOT NULL
	)`); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteStore) Get(ctx context.Context, checkPointID string) ([]byte, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var blob []byte
	err := s.db.QueryRowContext(ctx, `SELECT blob FROM eino_checkpoints WHERE id = ?`, checkPointID).Scan(&blob)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	out := make([]byte, len(blob))
	copy(out, blob)
	return out, true, nil
}

func (s *SQLiteStore) Set(ctx context.Context, checkPointID string, checkPoint []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO eino_checkpoints(id, blob) VALUES(?, ?)
		 ON CONFLICT(id) DO UPDATE SET blob = excluded.blob`,
		checkPointID, checkPoint,
	)
	return err
}

func (s *SQLiteStore) resetKey(ctx context.Context, checkPointID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.ExecContext(ctx, `DELETE FROM eino_checkpoints WHERE id = ?`, checkPointID)
	return err
}

var _ compose.CheckPointStore = (*SQLiteStore)(nil)
