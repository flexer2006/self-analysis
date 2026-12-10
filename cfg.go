package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	envMongoHost       = "MONGO_HOST"
	envMongoPort       = "MONGO_PORT"
	envMongoDBName     = "MONGO_DB_NAME"
	envMongoAuthSource = "MONGO_AUTH_SOURCE"

	envSecretDir = "SECRET_DIR"

	envHTTPHost              = "HTTP_HOST"
	envHTTPPort              = "HTTP_PORT"
	envHTTPReadHeaderTimeout = "HTTP_READ_HEADER_TIMEOUT"
	envHTTPReadTimeout       = "HTTP_READ_TIMEOUT"
	envHTTPWriteTimeout      = "HTTP_WRITE_TIMEOUT"
	envHTTPIdleTimeout       = "HTTP_IDLE_TIMEOUT"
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

type httpConfig struct {
	host, port                     string
	readHeaderTimeout, readTimeout time.Duration
	writeTimeout, idleTimeout      time.Duration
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

func (c *httpConfig) load() error {
	fields := [...]struct {
		name string
		val  *string
	}{
		{envHTTPHost, &c.host},
		{envHTTPPort, &c.port},
	}

	for _, f := range fields {
		*f.val = strings.TrimSpace(os.Getenv(f.name))
		if *f.val == "" {
			return ValidationError(f.name)
		}
	}

	port, err := strconv.Atoi(c.port)
	if err != nil || port < 1 || port > 65535 {
		return ValidationError(envHTTPPort)
	}

	timeouts := [...]struct {
		name string
		val  *time.Duration
	}{
		{envHTTPReadHeaderTimeout, &c.readHeaderTimeout},
		{envHTTPReadTimeout, &c.readTimeout},
		{envHTTPWriteTimeout, &c.writeTimeout},
		{envHTTPIdleTimeout, &c.idleTimeout},
	}

	for _, f := range timeouts {
		value := strings.TrimSpace(os.Getenv(f.name))
		if value == "" {
			return ValidationError(f.name)
		}

		d, errP := time.ParseDuration(value)
		if errP != nil {
			return fmt.Errorf("parse %s: %w", f.name, errP)
		}

		if d <= 0 {
			return ValidationError(f.name)
		}

		*f.val = d
	}

	return nil
}
