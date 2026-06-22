package config

import (
	"fmt"
	"log"
	"os"

	"github.com/captainhbb/proximity-service/internal/domain"
	"github.com/goccy/go-yaml"
)


func LoadConfig(path string) (domain.Config, error) {
	var cfg domain.Config
	data, err := os.ReadFile(path)
	if err != nil {
		return domain.Config{}, err
	}
	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return domain.Config{}, err
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("JWT_SECRET is not set in environment variable")
		jwtSecret = cfg.JWTSecret
		if jwtSecret == "" {
			return domain.Config{}, fmt.Errorf("JWT_SECRET is not set in config file or environment variable")
		}
	}
	cfg.JWTSecret = jwtSecret

	if cfg.ServerPort == "" {
		return domain.Config{}, fmt.Errorf("server_port is not set in config file")
	}

	return cfg, nil
}
