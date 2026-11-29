package main

import (
	"errors"
	"os"
)

type mongoConfig struct {
	host       string
	port       string
	database   string
	authSource string
}

func loadMongoConfig() (mongoConfig, error) {
	cfg := mongoConfig{
		host:       os.Getenv("MONGO_HOST"),
		port:       os.Getenv("MONGO_PORT"),
		database:   os.Getenv("MONGO_DB_NAME"),
		authSource: os.Getenv("MONGO_AUTH_SOURCE"),
	}

	if cfg.host == "" || cfg.port == "" ||
		cfg.database == "" || cfg.authSource == "" {
		return mongoConfig{}, errors.New("missing MongoDB configuration")
	}

	return cfg, nil
}

func main() {
	// cfg, err := loadMongoConfig()
	// if err != nil {
	// 	log.Fatalf("fatal: load MongoDB config: %v", err)
	// }
}
