// Package config loads optional TOML (LGINX_CONFIG or config/config.toml) for tools such as MCP.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// MCPServer MCP server entry (matches fkteams config shape under [custom]).
type MCPServer struct {
	Name          string   `toml:"name"`
	Desc          string   `toml:"desc"`
	Enabled       bool     `toml:"enabled"`
	Timeout       int      `toml:"timeout"`
	URL           string   `toml:"url,omitempty"`
	Command       string   `toml:"command,omitempty"`
	EnvVars       []string `toml:"env_vars,omitempty"`
	Args          []string `toml:"args,omitempty"`
	TransportType string   `toml:"transport_type"`
}

// Custom holds custom mode settings from TOML [custom].
type Custom struct {
	MCPServers []MCPServer `toml:"mcp_servers"`
}

// Root is the minimal top-level shape needed by pkg/tools/mcp.
type Root struct {
	Custom Custom `toml:"custom"`
}

// ReadPaths returns config file paths in search order (first hit wins in Get).
func ReadPaths() []string {
	var paths []string
	if p := os.Getenv("LGINX_CONFIG"); p != "" {
		paths = append(paths, p)
	}
	paths = append(paths, "config/config.toml", "../config/config.toml")
	paths = append(paths, filepath.Join("data", "lginx_config.toml"))
	if d := os.Getenv("LGINX_DATA_DIR"); d != "" {
		paths = append(paths, filepath.Join(d, "lginx_config.toml"))
	}
	return paths
}

// Get loads configuration from the first existing path in ReadPaths(), or returns empty Root.
func Get() (*Root, error) {
	for _, path := range ReadPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read config %s: %w", path, err)
		}
		var root Root
		if err := toml.Unmarshal(data, &root); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
		return &root, nil
	}
	return &Root{}, nil
}

// LoadFile reads a TOML config file or returns an empty Root if the file does not exist.
func LoadFile(path string) (*Root, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Root{}, nil
		}
		return nil, err
	}
	var root Root
	if err := toml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &root, nil
}

// SaveFile writes root to path atomically (temp file + rename).
func SaveFile(path string, root *Root) error {
	if root == nil {
		root = &Root{}
	}
	data, err := toml.Marshal(root)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
