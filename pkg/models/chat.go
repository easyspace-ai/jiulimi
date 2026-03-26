package models

// ChatThread is a persisted DeerFlow / harness conversation thread.
type ChatThread struct {
	ID        string `gorm:"primaryKey;size:96"`
	CreatedAt int64  `gorm:"not null;index"`
	// MetaJSON holds JSON-encoded map[string]string (thread metadata, e.g. project_id, title).
	MetaJSON string `gorm:"type:text"`
}

func (ChatThread) TableName() string { return "lgx_threads" }

// ChatMessage is one row per user/assistant message in a thread.
type ChatMessage struct {
	ID        string `gorm:"primaryKey;size:96"`
	ThreadID  string `gorm:"index;size:96;not null"`
	Role      string `gorm:"size:16;not null"`
	Content   string `gorm:"type:text"`
	FilesJSON string `gorm:"type:text"`
	MetaJSON  string `gorm:"type:text"`
	CreatedAt int64  `gorm:"not null"`
}

func (ChatMessage) TableName() string { return "lgx_messages" }

// ProjectWorkspaceRow stores the full projects workspace JSON (same shape as projects.json).
// Exactly one row with ID=1 is used.
type ProjectWorkspaceRow struct {
	ID      uint   `gorm:"primaryKey"`
	Payload string `gorm:"type:text;not null"`
}

func (ProjectWorkspaceRow) TableName() string { return "lgx_project_workspace" }
