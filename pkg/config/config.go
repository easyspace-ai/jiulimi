// Package config loads optional TOML (LGINX_CONFIG or config/config.toml) for tools such as MCP.
package config

import (
	"fmt"
	"os"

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

// Get loads configuration from LGINX_CONFIG, or the first existing path in
// config/config.toml and ../config/config.toml (relative to cwd), or returns empty Custom.
func Get() (*Root, error) {
	path := os.Getenv("LGINX_CONFIG")
	if path == "" {
		for _, p := range []string{"config/config.toml", "../config/config.toml"} {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	if path == "" {
		return &Root{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var root Root
	if err := toml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &root, nil
}
