package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const (
	envMongoHost       = "MONGO_HOST"
	envMongoPort       = "MONGO_PORT"
	envMongoDBName     = "MONGO_DB_NAME"
	envMongoAuthSource = "MONGO_AUTH_SOURCE"
	envSecretDir       = "SECRET_DIR"
)

const (
	secretDirPath           = "./secrets"
	secretMongoUsernameFile = "mongo_db_username"
	secretMongoPasswordFile = "mongo_db_password"
)

type mongoConfig struct {
	host, port           string
	database, authSource string
}

func (c *mongoConfig) load() (any, error) {
	c.host = strings.TrimSpace(os.Getenv(envMongoHost))
	c.port = strings.TrimSpace(os.Getenv(envMongoPort))
	c.database = strings.TrimSpace(os.Getenv(envMongoDBName))
	c.authSource = strings.TrimSpace(os.Getenv(envMongoAuthSource))

	for _, f := range [...]string{c.host, c.port, c.database, c.authSource} {
		if f == "" {
			return nil, fmt.Errorf("missing MongoDB configuration")
		}
	}

	return c, nil
}

type mongoSecret struct{ user, password string }

func (s *mongoSecret) load() (any, error) {
	secDir := strings.TrimSpace(os.Getenv(envSecretDir))
	if secDir == "" {
		secDir = secretDirPath
	}

	user, err := os.ReadFile(filepath.Join(secDir, secretMongoUsernameFile))
	if err != nil {
		return nil, fmt.Errorf("read mongo username: %w", err)
	}

	pass, err := os.ReadFile(filepath.Join(secDir, secretMongoPasswordFile))
	if err != nil {
		return nil, fmt.Errorf("read mongo password: %w", err)
	}

	s.user = string(bytes.TrimSpace(user))
	s.password = string(bytes.TrimSpace(pass))

	for _, f := range [...]string{s.user, s.password} {
		if f == "" {
			return nil, fmt.Errorf("missing MongoDB secret values")
		}
	}

	return s, nil
}

type configurable interface{ load() (any, error) }

func main() {
	_ = godotenv.Load()

	var cfgConf configurable = new(mongoConfig)
	loadedCfg, err := cfgConf.load()
	if err != nil {
		log.Fatalf("fatal: load MongoDB config: %v", err)
	}
	cfg := loadedCfg.(*mongoConfig)

	var secConf configurable = new(mongoSecret)
	loadedSec, err := secConf.load()
	if err != nil {
		log.Fatalf("fatal: load MongoDB secret: %v", err)
	}
	secret := loadedSec.(*mongoSecret)

	u := url.URL{
		Scheme: "mongodb",
		Host:   fmt.Sprintf("%s:%s", cfg.host, cfg.port),
		Path:   "/" + cfg.database,
		RawQuery: url.Values{
			"authSource":  {cfg.authSource},
			"retryWrites": {"true"},
		}.Encode(),
	}
	uri := u.String()

	clientOpts := options.Client().
		ApplyURI(uri).
		SetAuth(options.Credential{
			AuthSource: cfg.authSource,
			Username:   secret.user,
			Password:   secret.password,
		})

	ctx := context.Background()

	mclient, err := mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("fatal: connect MongoDB: %v", err)
	}

	defer func() {
		if err = mclient.Disconnect(ctx); err != nil {
			log.Printf("warning: disconnect error: %v", err)
		}
	}()

	if err = mclient.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("fatal: ping MongoDB failed: %v", err)
	}

	fmt.Println("✅ MongoDB connection established")
}
