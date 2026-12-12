// internal/config/config.go
package config

import (
	"fmt"
	"os"
	"strings"
)

type DbConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	Name     string
}

type Config struct {
	Db       *DbConfig
	HTTPAddr string
}

func Load() (*Config, error) {
	dbConfig, err := getDbConfig()
	if err != nil {
		return nil, err
	}

	port := getEnv("HTTP_PORT", "8080")

	return &Config{
		Db:       dbConfig,
		HTTPAddr: ":" + port,
	}, nil
}

func getEnv(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if ok {
		return val
	}

	return fallback
}

func getDbConfig() (*DbConfig, error) {
	err := checkKeys()
	if err != nil {
		return nil, err
	}

	return &DbConfig{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		Name:     os.Getenv("DB_NAME"),
	}, nil
}

func checkKeys() error {
	keys := []string{"DB_USER", "DB_PASSWORD", "DB_HOST", "DB_PORT", "DB_NAME"}
	missingKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		v, ok := os.LookupEnv(key)
		if !ok || v == "" {
			missingKeys = append(missingKeys, key)
			continue
		}
	}

	l := len(missingKeys)
	if l > 0 {
		return fmt.Errorf("missing env: %s", strings.Join(missingKeys, ", "))
	}

	return nil
}
