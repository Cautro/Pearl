package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	JWTSecret   string
	DatabaseURL string
	Issuer      string   // publisher token
	Audience    []string // for whom the token is intended
	AccessTTL   time.Duration
	Leeway      time.Duration
	Port        int
	BcryptCost  int // 0 - default cost
}

func Load() (*Config, error) {
	jwtSecret := os.Getenv("JWTSecret")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWTSecret in env is empty")
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		return nil, fmt.Errorf("Port in env is empty")
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("Internal server error")
	}

	db := os.Getenv("DatabaseURL")
	if db == "" {
		return nil, fmt.Errorf("DatabaseURL in env is empty")
	}

	issuer := os.Getenv("Issuer")
	if issuer == "" {
		return nil, fmt.Errorf("Issuer in env is empty")
	}

	audience := os.Getenv("Audience")
	if audience == "" {
		return nil, fmt.Errorf("Audience in env is empty")
	}

	audienceSlice := strings.Split(audience, ",")

	accessTTLStr := os.Getenv("AccessTTL")
	if accessTTLStr == "" {
		return nil, fmt.Errorf("AccessTTL in env is empty")
	}

	accessTTL, err := time.ParseDuration(accessTTLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid AccessTTL: %w", err)
	}

	leewayStr := os.Getenv("Leeway")
	if leewayStr == "" {
		return nil, fmt.Errorf("Leeway in env is empty")
	}

	leeway, err := time.ParseDuration(leewayStr)
	if err != nil {
		return nil, fmt.Errorf("invalid Leeway: %w", err)
	}

	bcryptCostStr := os.Getenv("BcryptCost")
	if bcryptCostStr == "" {
		return nil, fmt.Errorf("BcryptCost in env is empty")
	}

	bcryptCost, err := strconv.Atoi(bcryptCostStr)
	if err != nil {
		return nil, fmt.Errorf("Internal server error")
	}

	return &Config{
			JWTSecret:   jwtSecret,
			Port:        port,
			DatabaseURL: db,
			Issuer:      issuer,
			Audience:    audienceSlice,
			AccessTTL:   time.Duration(accessTTL),
			Leeway:      time.Duration(leeway),
			BcryptCost:  bcryptCost,
		},
		nil
}
