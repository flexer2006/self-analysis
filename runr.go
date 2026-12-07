package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const (
	fatal = "FATAL"
)

func init() { _ = godotenv.Load() }

func runApp() error {
	ctxMain, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if errM := runMongo(ctxMain); errM != nil {
		return errM
	}

	<-ctxMain.Done()

	log.Printf("\nShutdown signal received, shutdown app...")
	return nil
}

func runMongo(ctxMain context.Context) error {
	cfgMng := new(mongoConfig)
	secMng := new(mongoSecret)

	for _, l := range [...]loader{cfgMng, secMng} {
		if errL := l.load(); errL != nil {
			if errP, ok := errors.AsType[*fs.PathError](errL); ok {
				return fmt.Errorf("%s: secMng file not found: %s (%w)", fatal, errP.Path, errP.Err)
			}
			if errV, ok := errors.AsType[ValidationError](errL); ok {
				return fmt.Errorf("%s: validation error: %w", fatal, errV)
			}

			return fmt.Errorf("%s: unexpected error: %w", fatal, errL)
		}
	}

	uri := mngConnStr(cfgMng.host, cfgMng.port, cfgMng.database, cfgMng.authSource)

	clientOpts := options.Client().
		ApplyURI(uri).
		SetAuth(options.Credential{
			AuthSource: cfgMng.authSource,
			Username:   secMng.user,
			Password:   secMng.password,
		})

	mclient, closeMongo, errS := newMngClient(clientOpts)
	if errS != nil {
		return fmt.Errorf("%s: connect mongo: %w", fatal, errS)
	}

	defer func() {
		errCl := closeMongo()
		if errCl != nil {
			log.Printf("problem: no close Mongo connect")
		}
	}()

	ctxP, cancel := context.WithTimeout(ctxMain, defaultTimeout)
	defer cancel()
	if errP := mclient.Ping(ctxP, readpref.Primary()); errP != nil {
		return fmt.Errorf("%s: ping MongoDB failed: %w", fatal, errP)
	}

	log.Printf("%v: ✅ MongoDB connection established", time.Now().Unix())
	return nil
}
