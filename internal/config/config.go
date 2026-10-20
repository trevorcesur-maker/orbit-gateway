package config

import "os"

type Config struct {
	DatabaseURL string
	RedisURL    string
	OpenAIKey   string
	OpenAIBase  string
}

func Load() Config {
	return Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		RedisURL:    os.Getenv("REDIS_URL"),
		OpenAIKey:   os.Getenv("OPENAI_API_KEY"),
		OpenAIBase:  os.Getenv("OPENAI_BASE_URL"),
	}
}
