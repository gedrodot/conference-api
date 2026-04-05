package database

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr   string
	Port   string
	User   string
	Passwd string
	DB     string
}

func NewConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	cfg := Config{
		Addr:   os.Getenv("POSTGRES_HOST"),
		Port:   os.Getenv("POSTGRES_PORT"),
		User:   os.Getenv("POSTGRES_USER"),
		Passwd: os.Getenv("POSTGRES_PASSWORD"),
		DB:     os.Getenv("POSTGRES_DB"),
	}

	if cfg.User == "" || cfg.Passwd == "" {
		log.Fatal("POSTGRES_USER  POSTGRES_PASSWORD")
	}
	return &cfg
}
