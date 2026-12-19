package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	JWTSecret            string
	ChatDBURL            string
	Issuer               string   // publisher token
	Audience             []string // for whom the token is intended
	AccessTTL            time.Duration
	Leeway               time.Duration
	Port                 int
	BcryptCost           int // 0 - default cost
	EditableDaysDuration int // the time during which a user can edit their message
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

	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("PORT must be between 1 and 65535")
	}

	editableDaysDurationStr := os.Getenv("EditableDaysDuration")
	if editableDaysDurationStr == "" {
		return nil, fmt.Errorf("EditableDaysDuration in env is empty")
	}

	editableDaysDuration, err := strconv.Atoi(editableDaysDurationStr)
	if err != nil {
		return nil, err
	}

	chatDB := os.Getenv("ChatDBURL")
	if chatDB == "" {
		return nil, fmt.Errorf("ChatDBURL in env is empty")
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
	bcryptCost, err := strconv.Atoi(bcryptCostStr)
	if err != nil {
		return nil, fmt.Errorf("Internal server error")
	}

	return &Config{
			JWTSecret:            jwtSecret,
			Port:                 port,
			ChatDBURL:            chatDB,
			Issuer:               issuer,
			Audience:             audienceSlice,
			AccessTTL:            time.Duration(accessTTL),
			Leeway:               time.Duration(leeway),
			BcryptCost:           bcryptCost,
			EditableDaysDuration: editableDaysDuration,
		},
		nil
}
