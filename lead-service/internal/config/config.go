package config

import "os"

type Config struct {
	ServerPort             string
	EvolutionWebhookSecret string
	EspoURL                string
	EspoAPIKey             string
	EspoBearerToken        string
	DefaultAssignedUserID  string
	LogLevel               string
}

func Load() *Config {
	return &Config{
		ServerPort:             getEnv("SERVER_PORT", "9090"),
		EvolutionWebhookSecret: getEnv("EVOLUTION_WEBHOOK_SECRET", ""),
		EspoURL:                getEnv("ESPO_URL", ""),
		EspoAPIKey:             getEnv("ESPO_API_KEY", ""),
		EspoBearerToken:        getEnv("ESPO_BEARER_TOKEN", ""),
		DefaultAssignedUserID:  getEnv("DEFAULT_ASSIGNED_USER_ID", ""),
		LogLevel:               getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
