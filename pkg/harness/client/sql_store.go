package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lginx/pkg/models"

	"gorm.io/gorm"
)

// SQLThreadStore persists threads to SQLite/Postgres via GORM.
type SQLThreadStore struct {
	db *gorm.DB
}

// NewSQLThreadStore requires a non-nil DB (typically models.DB after InitDB).
func NewSQLThreadStore(db *gorm.DB) *SQLThreadStore {
	if db == nil {
		panic("client.NewSQLThreadStore: nil db")
	}
	return &SQLThreadStore{db: db}
}

func errorsIsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func threadMetaJSON(m map[string]string) string {
	if m == nil {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func threadMetaFromJSON(raw string) map[string]string {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(s), &m); err != nil || m == nil {
		return nil
	}
	return m
}

func (s *SQLThreadStore) Create(ctx context.Context, thread *Thread) error {
	if thread == nil || thread.ID == "" {
		return fmt.Errorf("invalid thread")
	}
	row := models.ChatThread{
		ID:        thread.ID,
		CreatedAt: thread.CreatedAt,
		MetaJSON:  threadMetaJSON(thread.Metadata),
	}
	return s.db.WithContext(ctx).Create(&row).Error
}

func (s *SQLThreadStore) Get(ctx context.Context, id string) (*Thread, error) {
	var row models.ChatThread
	if err := s.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errorsIsNotFound(err) {
			return nil, fmt.Errorf("thread not found: %s", id)
		}
		return nil, err
	}
	return &Thread{
		ID:        row.ID,
		CreatedAt: row.CreatedAt,
		Metadata:  threadMetaFromJSON(row.MetaJSON),
	}, nil
}

func (s *SQLThreadStore) Delete(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Delete(&models.ChatThread{}, "id = ?", id).Error
}

func (s *SQLThreadStore) List(ctx context.Context, limit int, after, before string) ([]Thread, bool, error) {
	_ = after
	_ = before
	take := limit
	if take <= 0 {
		take = 20
	}
	var rows []models.ChatThread
	if err := s.db.WithContext(ctx).
		Model(&models.ChatThread{}).
		Order("created_at DESC").
		Limit(take + 1).
		Find(&rows).Error; err != nil {
		return nil, false, err
	}
	hasMore := len(rows) > take
	if hasMore {
		rows = rows[:take]
	}
	out := make([]Thread, len(rows))
	for i := range rows {
		out[i] = Thread{
			ID:        rows[i].ID,
			CreatedAt: rows[i].CreatedAt,
			Metadata:  threadMetaFromJSON(rows[i].MetaJSON),
		}
	}
	return out, hasMore, nil
}

func (s *SQLThreadStore) PatchMetadata(ctx context.Context, id string, patch map[string]string) error {
	var row models.ChatThread
	if err := s.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errorsIsNotFound(err) {
			return fmt.Errorf("thread not found: %s", id)
		}
		return err
	}
	meta := threadMetaFromJSON(row.MetaJSON)
	if meta == nil {
		meta = map[string]string{}
	}
	for k, v := range patch {
		meta[k] = v
	}
	row.MetaJSON = threadMetaJSON(meta)
	return s.db.WithContext(ctx).Model(&models.ChatThread{}).Where("id = ?", id).Update("meta_json", row.MetaJSON).Error
}

// SQLMessageStore persists chat messages.
type SQLMessageStore struct {
	db *gorm.DB
}

// NewSQLMessageStore requires a non-nil DB.
func NewSQLMessageStore(db *gorm.DB) *SQLMessageStore {
	if db == nil {
		panic("client.NewSQLMessageStore: nil db")
	}
	return &SQLMessageStore{db: db}
}

func msgFilesJSON(files []string) string {
	if len(files) == 0 {
		return ""
	}
	b, err := json.Marshal(files)
	if err != nil {
		return ""
	}
	return string(b)
}

func msgFilesFromJSON(raw string) []string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var f []string
	if json.Unmarshal([]byte(s), &f) != nil {
		return nil
	}
	return f
}

func msgMetaJSON(m map[string]string) string {
	if m == nil {
		return ""
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(b)
}

func msgMetaFromJSON(raw string) map[string]string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(s), &m); err != nil || m == nil {
		return nil
	}
	return m
}

func (s *SQLMessageStore) Create(ctx context.Context, msg *Message) error {
	if msg == nil || msg.ID == "" || msg.ThreadID == "" {
		return fmt.Errorf("invalid message")
	}
	row := models.ChatMessage{
		ID:        msg.ID,
		ThreadID:  msg.ThreadID,
		Role:      msg.Role,
		Content:   msg.Content,
		FilesJSON: msgFilesJSON(msg.Files),
		MetaJSON:  msgMetaJSON(msg.Metadata),
		CreatedAt: msg.CreatedAt,
	}
	return s.db.WithContext(ctx).Create(&row).Error
}

func (s *SQLMessageStore) List(ctx context.Context, threadID string, limit int, after, before string) ([]Message, bool, error) {
	_ = after
	_ = before
	var total int64
	if err := s.db.WithContext(ctx).Model(&models.ChatMessage{}).Where("thread_id = ?", threadID).Count(&total).Error; err != nil {
		return nil, false, err
	}
	q := s.db.WithContext(ctx).Where("thread_id = ?", threadID).Order("created_at ASC")
	hasMore := false
	if limit > 0 && total > int64(limit) {
		offset := int(total) - limit
		if offset < 0 {
			offset = 0
		}
		q = q.Offset(offset).Limit(limit)
		hasMore = total > int64(limit)
	}
	var rows []models.ChatMessage
	if err := q.Find(&rows).Error; err != nil {
		return nil, false, err
	}
	out := make([]Message, len(rows))
	for i := range rows {
		out[i] = Message{
			ID:        rows[i].ID,
			ThreadID:  rows[i].ThreadID,
			Role:      rows[i].Role,
			Content:   rows[i].Content,
			Files:     msgFilesFromJSON(rows[i].FilesJSON),
			CreatedAt: rows[i].CreatedAt,
			Metadata:  msgMetaFromJSON(rows[i].MetaJSON),
		}
	}
	return out, hasMore, nil
}

func (s *SQLMessageStore) DeleteByThread(ctx context.Context, threadID string) error {
	return s.db.WithContext(ctx).Where("thread_id = ?", threadID).Delete(&models.ChatMessage{}).Error
}
