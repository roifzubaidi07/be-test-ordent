package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	Port int `yaml:"port"`
}

type JWTConfig struct {
	Secret       string `yaml:"secret"`
	Issuer       string `yaml:"issuer"`
	TokenTTLMins int    `yaml:"token_ttl_minutes"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

type UserConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Role     string `yaml:"role"`
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	JWT      JWTConfig      `yaml:"jwt"`
	Database DatabaseConfig `yaml:"database"`
	Users    []UserConfig   `yaml:"users"`
	// databaseURL set from DATABASE_URL env or built from Database (same package only)
	databaseURL string
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	// Override from env (for Docker)
	if u := os.Getenv("DATABASE_URL"); u != "" {
		cfg.databaseURL = u
	} else if cfg.Database.Host != "" {
		cfg.databaseURL = cfg.DSN()
	}
	return &cfg, nil
}

// DSN returns PostgreSQL connection string. Prefer DATABASE_URL env if set.
func (c *Config) DSN() string {
	if c.databaseURL != "" {
		return c.databaseURL
	}
	ssl := c.Database.SSLMode
	if ssl == "" {
		ssl = "disable"
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host, c.Database.Port, c.Database.User, c.Database.Password, c.Database.DBName, ssl)
}

// UseDatabase returns true when app should use PostgreSQL.
func (c *Config) UseDatabase() bool {
	return c.Database.Host != "" || c.databaseURL != ""
}

