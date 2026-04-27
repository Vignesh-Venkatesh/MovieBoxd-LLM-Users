package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Vignesh-Venkatesh/MovieBoxd-LLM-Users/logger"
	"github.com/joho/godotenv"
)

type User struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Personality string `json:"personality"`
}

type SeedMovie struct {
	MovieId int    `json:"movie_id"`
	Title   string `json:"title"`
}

type Env struct {
	URL         string
	OllamaHost  string
	OllamaModel string
}

type Config struct {
	APIBaseURL  string
	OllamaHost  string
	OllamaModel string
	Users       []User
	SeedMovies  []SeedMovie
}

// loading config
func Load() (*Config, error) {
	// loading .env file
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("[ERROR] loading .env file: %w", err)
	}
	logger.Log("[SUCCESS] opened/loaded .env", "success") // .env opened/loaded successfully

	cfg := &Config{
		APIBaseURL:  os.Getenv("API_BASE_URL"),
		OllamaHost:  os.Getenv("OLLAMA_HOST"),
		OllamaModel: os.Getenv("OLLAMA_MODEL"),
	}

	// loading users from user.json
	data, err := os.ReadFile("users.json")
	if err != nil {
		return nil, fmt.Errorf("[ERROR] opening users.json: %w", err)
	}
	logger.Log("[SUCCESS] opened users.json", "success") // users.json opened successfully
	err = json.Unmarshal(data, &cfg.Users)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] unmarshalling users json: %w", err)
	}
	if len(cfg.Users) == 0 {
		return nil, fmt.Errorf("[ERROR] no users found in users.json")
	}

	// loading seed movies from seed_movies.json
	data, err = os.ReadFile("seed_movies.json")
	if err != nil {
		return nil, fmt.Errorf("[ERROR] opening seed_movies.json: %w", err)
	}
	logger.Log("[SUCCESS] opened seed_movies.json", "success") // seed_movies.json opened successfully
	err = json.Unmarshal(data, &cfg.SeedMovies)
	if err != nil {
		return nil, fmt.Errorf("[ERROR] unmarshalling seed_movies json: %w", err)
	}
	if len(cfg.SeedMovies) == 0 {
		return nil, fmt.Errorf("[ERROR] no movies found in seed_movies.json")
	}

	logger.Log("[SUCCESS] config set", "success")
	return cfg, nil
}
