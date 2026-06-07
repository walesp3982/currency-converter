package config

import (
	"os"
	"strconv"
)

type AppConfig struct {
	APIKey   string
	BaseURL  string
	CacheTTL int
}

// Get a value of key of environment.
// If not exist panic the program
func getEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		panic(key + " is required")
	}
	return value
}

func New() AppConfig {
	api_key := getEnv("API_KEY")
	baseURL := getEnv("BASE_URL")
	cacheTTL := getEnv("CACHE_TTL")

	minutes, error := strconv.Atoi(cacheTTL)

	if error != nil {
		panic(error)
	}
	return AppConfig{
		APIKey:   api_key,
		BaseURL:  baseURL,
		CacheTTL: minutes,
	}
}
