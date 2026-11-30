package main

import (
	"context"
	"errors"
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

func main() {
	_ = godotenv.Load()

	ctxMain, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfgMng := new(mongoConfig)
	secMng := new(mongoSecret)

	for _, l := range [...]loader{cfgMng, secMng} {
		if errL := l.load(); errL != nil {
			if errP, ok := errors.AsType[*fs.PathError](errL); ok {
				log.Fatalf("fatal: secMng file not found: %s (%v)", errP.Path, errP.Err)
			}
			if errV, ok := errors.AsType[ValidationError](errL); ok {
				log.Fatalf("fatal: validation error: %s", errV)
			}

			log.Fatalf("fatal: unexpected error: %v", errL)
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
		log.Fatalf("fatal: connect mongo: %v", errS)
	}
	defer func() {
		errCl := closeMongo()
		if errCl != nil {
			log.Printf("problem: no close Mongo connect")
		}
	}()

	if errP := mclient.Ping(ctxMain, readpref.Primary()); errP != nil {
		log.Fatalf("fatal: ping MongoDB failed: %v", errP)
	}

	log.Printf("%v: ✅ MongoDB connection established", time.Now().Unix())

	<-ctxMain.Done()
	log.Printf("\nShutdown signal received, disconnecting...")
}
