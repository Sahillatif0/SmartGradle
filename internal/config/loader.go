package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	Cache  CacheConfig  `mapstructure:"cache"`
	Proxy  ProxyConfig  `mapstructure:"proxy"`
	Server ServerConfig `mapstructure:"server"`
	CI     CIConfig    `mapstructure:"ci"`
}

type CacheConfig struct {
	Dir           string `mapstructure:"dir"`
	MaxSizeGB     int    `mapstructure:"max_size_gb"`
	AutoCleanDays int    `mapstructure:"auto_clean_days"`
}

type ProxyConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	Port     int    `mapstructure:"port"`
	Upstream string `mapstructure:"upstream"`
}

type ServerConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	MaxConnections int    `mapstructure:"max_connections"`
}

type CIConfig struct {
	ExportFormat string `mapstructure:"export_format"`
}

func DefaultConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".smartgradle"), nil
}

func DefaultConfigPath() (string, error) {
	dir, err := DefaultConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath("$HOME/.smartgradle")
	viper.AddConfigPath(".")

	viper.SetDefault("cache.dir", "$HOME/.smartgradle")
	viper.SetDefault("cache.max_size_gb", 5)
	viper.SetDefault("cache.auto_clean_days", 30)
	viper.SetDefault("proxy.enabled", false)
	viper.SetDefault("proxy.port", 8081)
	viper.SetDefault("proxy.upstream", "https://services.gradle.org")
	viper.SetDefault("server.enabled", false)
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8081)
	viper.SetDefault("server.max_connections", 50)
	viper.SetDefault("ci.export_format", "env")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	path, err := DefaultConfigPath()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	viper.Set("cache", cfg.Cache)
	viper.Set("proxy", cfg.Proxy)
	viper.Set("server", cfg.Server)
	viper.Set("ci", cfg.CI)

	return viper.WriteConfigAs(path)
}
