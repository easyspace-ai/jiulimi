package models

import (
	"fmt"

	glsqlite "github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// InitDB initializes the database
func InitDB(dsn string, driver string) error {
	var dialector gorm.Dialector

	switch driver {
	case "sqlite":
		// Pure Go SQLite (no CGO); required for default gateway builds without a C toolchain.
		dialector = glsqlite.Open(dsn)
	case "postgres", "postgresql":
		if dsn == "" {
			return fmt.Errorf("postgres DSN is empty")
		}
		dialector = postgres.Open(dsn)
	default:
		return fmt.Errorf("unsupported driver: %s", driver)
	}

	var err error
	DB, err = gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return err
	}

	// Auto migrate
	return DB.AutoMigrate(
		&Agent{},
		&SkillLib{},
		&AgentSkill{},
		&ModelProvider{},
		&ProviderModel{},
		&ChatThread{},
		&ChatMessage{},
		&ProjectWorkspaceRow{},
		&ProjectUploadIndex{},
		&ProjectWorkIndex{},
	)
}
