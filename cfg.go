package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

type loader interface{ load() error }

type mongoConfig struct {
	host, port           string
	database, authSource string
}

type mongoSecret struct{ user, password string }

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
