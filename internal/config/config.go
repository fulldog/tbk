package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig              `yaml:"server"`
	Database  DatabaseConfig            `yaml:"database"`
	Logger    LoggerConfig              `yaml:"logger"`
	Auth      AuthConfig                `yaml:"auth"`
	Admin     AdminConfig               `yaml:"admin"`
	Platforms map[string]PlatformConfig `yaml:"platforms"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	DSN         string `yaml:"dsn"`
	AutoMigrate bool   `yaml:"auto_migrate"`
}

type LoggerConfig struct {
	Level       string `yaml:"level"`
	Development bool   `yaml:"development"`
}

type AuthConfig struct {
	JWTSecret       string `yaml:"jwt_secret"`
	TokenTTLMinutes int    `yaml:"token_ttl_minutes"`
}

type AdminConfig struct {
	Mobile   string `yaml:"mobile"`
	Nickname string `yaml:"nickname"`
	Password string `yaml:"password"`
}

func (c AuthConfig) TokenTTL() time.Duration {
	if c.TokenTTLMinutes <= 0 {
		return 24 * time.Hour
	}
	return time.Duration(c.TokenTTLMinutes) * time.Minute
}

type PlatformConfig struct {
	Enabled   bool   `yaml:"enabled"`
	AppKey    string `yaml:"app_key"`
	AppSecret string `yaml:"app_secret"`
	AdzoneID  string `yaml:"adzone_id"`
	Endpoint  string `yaml:"endpoint"`
	Mock      bool   `yaml:"mock"`
}

func Load(path string) (*Config, error) {
	cfg := defaultConfig()
	if path != "" {
		body, err := os.ReadFile(path)
		if err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
		} else if err := yaml.Unmarshal(body, cfg); err != nil {
			return nil, err
		}
	}
	applyEnv(cfg)
	return cfg, nil
}

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{Addr: ":8080", Mode: "debug"},
		Database: DatabaseConfig{
			DSN: "root:password@tcp(127.0.0.1:3306)/tbk?charset=utf8mb4&parseTime=True&loc=Local",
		},
		Logger: LoggerConfig{Level: "info", Development: true},
		Auth:   AuthConfig{JWTSecret: "change-me-in-production", TokenTTLMinutes: 1440},
		Admin:  AdminConfig{Nickname: "管理员"},
		Platforms: map[string]PlatformConfig{
			"taobao": {Enabled: true, Endpoint: "https://eco.taobao.com/router/rest", Mock: true},
			"tmall":  {Enabled: true, Endpoint: "https://eco.taobao.com/router/rest", Mock: true},
			"jd":     {Enabled: true, Endpoint: "https://api.jd.com/routerjson", Mock: true},
			"pdd":    {Enabled: true, Endpoint: "https://gw-api.pinduoduo.com/api/router", Mock: true},
		},
	}
}

func applyEnv(cfg *Config) {
	cfg.Server.Addr = envString("SERVER_ADDR", cfg.Server.Addr)
	cfg.Server.Mode = envString("GIN_MODE", cfg.Server.Mode)
	cfg.Database.DSN = envString("MYSQL_DSN", cfg.Database.DSN)
	cfg.Database.AutoMigrate = envBool("MYSQL_AUTO_MIGRATE", cfg.Database.AutoMigrate)
	cfg.Logger.Level = envString("LOG_LEVEL", cfg.Logger.Level)
	cfg.Logger.Development = envBool("LOG_DEVELOPMENT", cfg.Logger.Development)
	cfg.Auth.JWTSecret = envString("JWT_SECRET", cfg.Auth.JWTSecret)
	cfg.Auth.TokenTTLMinutes = envInt("JWT_TTL_MINUTES", cfg.Auth.TokenTTLMinutes)
	cfg.Admin.Mobile = envString("ADMIN_MOBILE", cfg.Admin.Mobile)
	cfg.Admin.Nickname = envString("ADMIN_NICKNAME", cfg.Admin.Nickname)
	cfg.Admin.Password = envString("ADMIN_PASSWORD", cfg.Admin.Password)

	for name, platform := range cfg.Platforms {
		prefix := "TBK_" + strings.ToUpper(name) + "_"
		platform.AppKey = expandOrEnv(platform.AppKey, prefix+"APP_KEY")
		platform.AppSecret = expandOrEnv(platform.AppSecret, prefix+"APP_SECRET")
		platform.AdzoneID = expandOrEnv(platform.AdzoneID, prefix+"ADZONE_ID")
		platform.Endpoint = envString(prefix+"ENDPOINT", platform.Endpoint)
		platform.Enabled = envBool(prefix+"ENABLED", platform.Enabled)
		platform.Mock = envBool(prefix+"MOCK", platform.Mock)
		cfg.Platforms[name] = platform
	}
}

func expandOrEnv(value, key string) string {
	expanded := os.ExpandEnv(value)
	if expanded == "" || expanded == value {
		return envString(key, expanded)
	}
	return expanded
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
