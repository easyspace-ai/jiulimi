package models

// ProjectUploadIndex 为「上传」列表行，便于 SQL 查询；与项目工作区 JSON 在保存时同步。
type ProjectUploadIndex struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"-"`
	ProjectID string `gorm:"index:idx_proj_upload;size:96;not null" json:"project_id"`
	UploadID  string `gorm:"size:96;not null" json:"id"`
	Name      string `gorm:"size:1024" json:"name"`
	Path      string `gorm:"size:2048" json:"path,omitempty"`
	AddedAt   string `gorm:"size:64" json:"added_at,omitempty"`
}

func (ProjectUploadIndex) TableName() string { return "lgx_project_uploads" }

// ProjectWorkIndex 为「作品」列表行（文件名/标题、虚拟路径等）。
type ProjectWorkIndex struct {
	ID              uint   `gorm:"primaryKey;autoIncrement" json:"-"`
	ProjectID       string `gorm:"index:idx_proj_work;size:96;not null" json:"project_id"`
	WorkID          string `gorm:"size:96;not null" json:"id"`
	Title           string `gorm:"size:1024" json:"title"`
	VirtualPath     string `gorm:"size:2048" json:"virtual_path,omitempty"`
	ThreadID        string `gorm:"size:96" json:"thread_id,omitempty"`
	Kind            string `gorm:"size:64" json:"kind,omitempty"`
	Snippet         string `gorm:"type:text" json:"snippet,omitempty"`
	SourceMessageID string `gorm:"size:96" json:"source_message_id,omitempty"`
	CreatedAt       string `gorm:"size:64" json:"created_at,omitempty"`
}

func (ProjectWorkIndex) TableName() string { return "lgx_project_works" }
