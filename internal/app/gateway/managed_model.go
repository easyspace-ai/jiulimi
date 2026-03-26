package gateway

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"lginx/pkg/harness/client"
	"lginx/pkg/models"
	"lginx/pkg/providers"

	"gorm.io/gorm"
)

const managedDeerNamePrefix = "lgx-"

// ManagedDeerModelName builds the Deer GET /models item `name` for a stored ProviderModel row.
func ManagedDeerModelName(providerModelID string) string {
	return managedDeerNamePrefix + providerModelID
}

// ParseManagedDeerName returns the ProviderModel primary key when name uses the lgx- prefix.
func ParseManagedDeerName(deerName string) (providerModelID string, ok bool) {
	if !strings.HasPrefix(deerName, managedDeerNamePrefix) {
		return "", false
	}
	id := strings.TrimPrefix(deerName, managedDeerNamePrefix)
	if id == "" {
		return "", false
	}
	return id, true
}

// ManagedModelLookup resolves lgx-* ids from the database for chat metadata["model"].
func ManagedModelLookup() client.ManagedModelLookup {
	return func(ctx context.Context, deerModelName string) (*client.ManagedModelConfig, error) {
		id, ok := ParseManagedDeerName(deerModelName)
		if !ok {
			return nil, nil
		}
		if models.DB == nil {
			return nil, fmt.Errorf("database not initialized")
		}
		var pm models.ProviderModel
		err := models.DB.Preload("Provider").Where("id = ?", id).First(&pm).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("managed model not found: %s", deerModelName)
		}
		if err != nil {
			return nil, err
		}
		p := pm.Provider
		t := providers.Detect(p.BaseURL, pm.ModelID)
		return &client.ManagedModelConfig{
			Provider: string(t),
			APIKey:   p.APIKey,
			BaseURL:  p.BaseURL,
			Model:    pm.ModelID,
		}, nil
	}
}

func (s *Server) mergedDeerModels() []ModelResponse {
	base := s.models.List()
	if models.DB == nil {
		return base
	}
	var rows []models.ProviderModel
	if err := models.DB.Preload("Provider").Find(&rows).Error; err != nil {
		return base
	}
	seen := make(map[string]struct{}, len(base)+len(rows))
	extra := make([]ModelResponse, 0, len(rows))
	for _, m := range base {
		seen[m.Name] = struct{}{}
	}
	for _, pm := range rows {
		if pm.Provider.ID == "" {
			continue
		}
		name := ManagedDeerModelName(pm.ID)
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		dname := pm.DisplayName
		if dname == "" {
			dname = pm.ModelID
		}
		extra = append(extra, ModelResponse{
			Name:        name,
			Model:       pm.ModelID,
			DisplayName: dname,
			Description: pm.Provider.Name + " · " + pm.Provider.BaseURL,
		})
	}
	out := make([]ModelResponse, 0, len(base)+len(extra))
	out = append(out, base...)
	out = append(out, extra...)
	return out
}

func deerModelResponseFromDB(id string) (ModelResponse, bool) {
	if models.DB == nil {
		return ModelResponse{}, false
	}
	var pm models.ProviderModel
	if err := models.DB.Preload("Provider").Where("id = ?", id).First(&pm).Error; err != nil {
		return ModelResponse{}, false
	}
	if pm.Provider.ID == "" {
		return ModelResponse{}, false
	}
	dname := pm.DisplayName
	if dname == "" {
		dname = pm.ModelID
	}
	return ModelResponse{
		Name:        ManagedDeerModelName(pm.ID),
		Model:       pm.ModelID,
		DisplayName: dname,
		Description: pm.Provider.Name + " · " + pm.Provider.BaseURL,
	}, true
}
