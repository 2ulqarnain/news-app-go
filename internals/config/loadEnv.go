package config

import (
	"fmt"
	"os"
)

type Config struct {
	PORT   string
	DBPath string
}

func LoadEnv() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		fmt.Println("environment variable for port is not set, loading default")
		port = "8100"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		fmt.Println("environment variable for db path is not set, loading default")
		dbPath = "db/news.db"
	}

	return &Config{
		PORT:   port,
		DBPath: dbPath,
	}
}
