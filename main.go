package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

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
	defaultSecretDirPath    = "./secrets"
	secretMongoUsernameFile = "mongo_db_username"
	secretMongoPasswordFile = "mongo_db_password"
)

type ValidationError string

func (e ValidationError) Error() string {
	return fmt.Sprintf("missing required field: %q", string(e))
}

type loader interface {
	load() error
}

type mongoConfig struct {
	host, port           string
	database, authSource string
}

type mongoSecret struct {
	user, password string
}

func (c *mongoConfig) load() error {
	fields := [...]struct {
		name string
		val  *string
	}{
		{envMongoHost, &c.host},
		{envMongoPort, &c.port},
		{envMongoDBName, &c.database},
		{envMongoAuthSource, &c.authSource},
	}

	for _, f := range fields {
		*f.val = strings.TrimSpace(os.Getenv(f.name))
		if *f.val == "" {
			return ValidationError(f.name)
		}
	}

	return nil
}

func (s *mongoSecret) load() error {
	secDir := strings.TrimSpace(os.Getenv(envSecretDir))
	if secDir == "" {
		secDir = defaultSecretDirPath
	}

	fields := [...]struct {
		fileName string
		target   *string
	}{
		{secretMongoUsernameFile, &s.user},
		{secretMongoPasswordFile, &s.password},
	}

	for _, f := range fields {
		content, err := os.ReadFile(filepath.Join(secDir, f.fileName))
		if err != nil {
			return fmt.Errorf("read secret file %q: %w", f.fileName, err)
		}

		*f.target = string(bytes.TrimSpace(content))
		if *f.target == "" {
			return ValidationError(f.fileName)
		}
	}

	return nil
}

func main() {
	_ = godotenv.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := new(mongoConfig)
	secret := new(mongoSecret)

	for _, l := range []loader{cfg, secret} {
		if err := l.load(); err != nil {
			if pathErr, ok := errors.AsType[*fs.PathError](err); ok {
				log.Fatalf("fatal: secret file not found: %s (%v)", pathErr.Path, pathErr.Err)
			}
			if valErr, ok := errors.AsType[ValidationError](err); ok {
				log.Fatalf("fatal: validation error: %s", valErr)
			}
			log.Fatalf("fatal: unexpected error: %v", err)
		}
	}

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

	mclient, err := mongo.Connect(clientOpts)
	if err != nil {
		log.Fatalf("fatal: connect MongoDB: %v", err)
	}

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err = mclient.Disconnect(disconnectCtx); err != nil {
			log.Printf("warning: disconnect error: %v", err)
		}
	}()

	if err = mclient.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatalf("fatal: ping MongoDB failed: %v", err)
	}

	fmt.Println("✅ MongoDB connection established")

	<-ctx.Done()
	fmt.Println("\nShutdown signal received, disconnecting...")
}
