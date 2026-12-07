package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func setMongoEnv(t *testing.T, host, port, db, src string) {
	t.Helper()

	t.Setenv(envMongoHost, host)
	t.Setenv(envMongoPort, port)
	t.Setenv(envMongoDBName, db)
	t.Setenv(envMongoAuthSource, src)
}

func useSecretDir(t *testing.T, files map[string]string) {
	t.Helper()

	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write secret %q: %v", name, err)
		}
	}
	t.Setenv(envSecretDir, dir)
}

func requireValidationError(t *testing.T, err error, field string) {
	t.Helper()

	valErr, ok := errors.AsType[ValidationError](err)
	if !ok {
		t.Fatalf("err = %v, want ValidationError(%q)", err, field)
	}
	if string(valErr) != field {
		t.Fatalf("ValidationError = %q, want %q", valErr, field)
	}
}

func requirePathError(t *testing.T, err error) {
	t.Helper()

	if _, ok := errors.AsType[*fs.PathError](err); !ok {
		t.Fatalf("err = %v, want *fs.PathError", err)
	}
}

func TestMongoConfigLoad(t *testing.T) {
	setMongoEnv(t, " 127.0.0.1 ", " 27017 ", " mondb ", " admin ")
	useSecretDir(t, map[string]string{
		secretMongoUsernameFile: " user \n",
		secretMongoPasswordFile: " secret pass\n",
	})

	cfg := new(mongoConfig)
	if err := cfg.load(); err != nil {
		t.Fatalf("load() unexpected err = %v", err)
	}

	want := mongoConfig{host: "127.0.0.1", port: "27017", database: "mondb", authSource: "admin"}
	if *cfg != want {
		t.Fatalf("load() = %+v, want %+v", *cfg, want)
	}
}

func TestMongoSecretLoad(t *testing.T) {
	useSecretDir(t, map[string]string{
		secretMongoUsernameFile: " user \n",
		secretMongoPasswordFile: " secret pass\n",
	})

	sec := new(mongoSecret)
	if err := sec.load(); err != nil {
		t.Fatalf("load() unexpected err = %v", err)
	}
	if sec.user != "user" || sec.password != "secret pass" {
		t.Fatalf("load() = (%q, %q), want (%q, %q)", sec.user, sec.password, "user", "secret pass")
	}
}

func TestMongoConfigLoadMissingField(t *testing.T) {
	invariants := [...]struct {
		name, missing string
	}{
		{name: "host", missing: envMongoHost},
		{name: "port", missing: envMongoPort},
		{name: "database", missing: envMongoDBName},
		{name: "auth_source", missing: envMongoAuthSource},
	}

	for _, tc := range invariants {
		t.Run(tc.name, func(t *testing.T) {
			setMongoEnv(t, "host", "port", "db", "src")
			useSecretDir(t, map[string]string{
				secretMongoUsernameFile: "user",
				secretMongoPasswordFile: "pass",
			})
			t.Setenv(tc.missing, "")

			requireValidationError(t, new(mongoConfig).load(), tc.missing)
		})
	}
}

func TestMongoConfigLoadFirstMissingWins(t *testing.T) {
	setMongoEnv(t, "", "", "db", "src")
	useSecretDir(t, map[string]string{
		secretMongoUsernameFile: "user",
		secretMongoPasswordFile: "pass",
	})

	requireValidationError(t, new(mongoConfig).load(), envMongoHost)
}

func TestMongoSecretLoadErrors(t *testing.T) {
	t.Run("missing_dir", func(t *testing.T) {
		setMongoEnv(t, "host", "port", "db", "src")
		t.Setenv(envSecretDir, filepath.Join(t.TempDir(), "nope"))

		requirePathError(t, new(mongoSecret).load())
	})

	t.Run("missing_username_file", func(t *testing.T) {
		setMongoEnv(t, "host", "port", "db", "src")
		useSecretDir(t, map[string]string{secretMongoPasswordFile: "pass"})

		requirePathError(t, new(mongoSecret).load())
	})

	t.Run("empty_password", func(t *testing.T) {
		setMongoEnv(t, "host", "port", "db", "src")
		useSecretDir(t, map[string]string{
			secretMongoUsernameFile: "user",
			secretMongoPasswordFile: " \n",
		})

		requireValidationError(t, new(mongoSecret).load(), secretMongoPasswordFile)
	})
}
