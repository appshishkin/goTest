package config

import "os"

// Config содержит runtime-настройки приложения.
type Config struct {
	ServerAddr string
	DBPath     string
}

// Load читает конфиг из env и подставляет дефолты.
func Load() Config {
	return Config{
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		DBPath:     getEnv("DB_PATH", "./links.db"),
	}
}

// getEnv возвращает значение env-переменной или fallback, если она не задана.
func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
