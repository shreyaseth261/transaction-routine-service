package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppPort        string
	AppEnv         string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBRootPassword string
}

// MustLoad initializes configuration from environment variables, using .env as a local fallback.
func MustLoad() Config {
	loadDotEnv(".env")

	cfg := Config{
		AppPort:        getEnv("APP_PORT", "8080"),
		AppEnv:         getEnv("APP_ENV", "local"),
		DBHost:         getEnv("DB_HOST", "127.0.0.1"),
		DBPort:         getEnv("DB_PORT", "3306"),
		DBName:         getEnv("DB_NAME", "transaction_routine"),
		DBUser:         getEnv("DB_USER", "app_user"),
		DBPassword:     getEnv("DB_PASSWORD", "app_password"),
		DBRootPassword: getEnv("DB_ROOT_PASSWORD", "root_password"),
	}

	required := map[string]string{
		"APP_PORT":    cfg.AppPort,
		"DB_HOST":     cfg.DBHost,
		"DB_PORT":     cfg.DBPort,
		"DB_NAME":     cfg.DBName,
		"DB_USER":     cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
	}

	for key, value := range required {
		if value == "" {
			panic(fmt.Sprintf("required config %s is empty", key))
		}
	}

	return cfg
}

// DSN builds the MySQL connection string used by database/sql.
func (c Config) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&multiStatements=true",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

// loadDotEnv is a lightweight .env reader so local development does not need an extra package.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}

		// Real environment variables win over .env values so containers/CI can override local defaults.
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
