package gateway

import (
	"lginx/pkg/models"

	"gorm.io/gorm"
)

// syncProjectAssetTables replaces denormalized upload/work rows from the current workspace snapshot.
func syncProjectAssetTables(db *gorm.DB, w ProjectsWorkspace) error {
	tx := db.Begin()
	if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.ProjectUploadIndex{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.ProjectWorkIndex{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if w.Projects == nil {
		return tx.Commit().Error
	}
	for pid, p := range w.Projects {
		for _, u := range p.Uploads {
			row := models.ProjectUploadIndex{
				ProjectID: pid,
				UploadID:  u.ID,
				Name:      u.Name,
				Path:      u.Path,
				AddedAt:   u.AddedAt,
			}
			if err := tx.Create(&row).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
		for _, wk := range p.Works {
			row := models.ProjectWorkIndex{
				ProjectID:       pid,
				WorkID:          wk.ID,
				Title:           wk.Title,
				VirtualPath:     wk.VirtualPath,
				ThreadID:        wk.ThreadID,
				Kind:            wk.Kind,
				Snippet:         wk.Snippet,
				SourceMessageID: wk.SourceMessageID,
				CreatedAt:       wk.CreatedAt,
			}
			if err := tx.Create(&row).Error; err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit().Error
}
