package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Connection struct {
	Name     string   `json:"name"`
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	User     string   `json:"user"`
	Password string   `json:"password,omitempty"`
	KeyPath  string   `json:"key_path,omitempty"`
	Tags     []string `json:"tags,omitempty"`
}

type Config struct {
	Connections []Connection `json:"connections"`
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".sshef")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(configDir, "connections.json"), nil
}

func Load() (*Config, error) {
	path, err := getConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Connections: []Connection{}}, nil
		}
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Save() error {
	path, err := getConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func (c *Config) Add(conn Connection) error {
	for _, existing := range c.Connections {
		if existing.Name == conn.Name {
			return errors.New("connection with this name already exists")
		}
	}

	c.Connections = append(c.Connections, conn)
	return c.Save()
}

func (c *Config) Remove(name string) error {
	for i, conn := range c.Connections {
		if conn.Name == name {
			c.Connections = append(c.Connections[:i], c.Connections[i+1:]...)
			return c.Save()
		}
	}
	return errors.New("connection not found")
}

func (c *Config) Get(name string) (*Connection, error) {
	for _, conn := range c.Connections {
		if conn.Name == name {
			return &conn, nil
		}
	}
	return nil, errors.New("connection not found")
}

func (c *Config) Update(name string, updated Connection) error {
	for i, conn := range c.Connections {
		if conn.Name == name {
			c.Connections[i] = updated
			return c.Save()
		}
	}
	return errors.New("connection not found")
}

func (c *Config) List() []Connection {
	return c.Connections
}

func (c *Config) Search(query string) []Connection {
	var results []Connection
	query = strings.ToLower(query)

	for _, conn := range c.Connections {
		if strings.Contains(strings.ToLower(conn.Name), query) ||
			strings.Contains(strings.ToLower(conn.Host), query) ||
			strings.Contains(strings.ToLower(conn.User), query) {
			results = append(results, conn)
			continue
		}
		for _, tag := range conn.Tags {
			if strings.Contains(strings.ToLower(tag), query) {
				results = append(results, conn)
				break
			}
		}
	}
	return results
}
