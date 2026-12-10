package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const fatal = "FATAL"

func runApp() (retErr error) {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	httpCfg := new(httpConfig)
	if errL := httpCfg.load(); errL != nil {
		return fmt.Errorf("load HTTP config: %w", errL)
	}

	repo, closeMongo, errR := runMongo(ctx)
	if errR != nil {
		return fmt.Errorf("initialize MongoDB: %w", errR)
	}

	defer func() {
		if errC := closeMongo(); errC != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close MongoDB: %w", errC))
		}
	}()

	srv := server(httpCfg, repo)
	defer func() {
		if errC := srv.Close(); errC != nil {
			retErr = errors.Join(retErr, fmt.Errorf("close HTTP server: %w", errC))
		}
	}()

	go runAnalyzer(ctx, repo, analyzerTimeout)

	if errR := runServer(ctx, srv); errR != nil {
		return fmt.Errorf("run HTTP server: %w", errR)
	}

	if ctx.Err() != nil {
		log.Println("Shutdown signal received")
	}

	return nil
}

func runServer(ctx context.Context, srv *http.Server) error {
	if ctx.Err() != nil {
		return nil
	}

	errCh := make(chan error, 1)

	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return normalizeServerError(err)

	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		defaultTimeout,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		closeErr := srv.Close()
		if closeErr != nil {
			closeErr = fmt.Errorf("force close: %w", closeErr)
		}
		serveErr := <-errCh

		return errors.Join(
			fmt.Errorf("graceful shutdown: %w", err),
			closeErr,
			normalizeServerError(serveErr),
		)
	}

	return normalizeServerError(<-errCh)
}

func normalizeServerError(err error) error {
	if err == nil || errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return fmt.Errorf("serve: %w", err)
}

func runMongo(ctxMain context.Context) (*GoroutineRepo, func() error, error) {
	cfgMng := new(mongoConfig)
	secMng := new(mongoSecret)

	for _, l := range [...]loader{cfgMng, secMng} {
		if errL := l.load(); errL != nil {
			if errP, ok := errors.AsType[*fs.PathError](errL); ok {
				return nil, nil, fmt.Errorf("%s: secMng file not found: %s (%w)", fatal, errP.Path, errP.Err)
			}
			if errV, ok := errors.AsType[ValidationError](errL); ok {
				return nil, nil, fmt.Errorf("%s: validation error: %w", fatal, errV)
			}

			return nil, nil, fmt.Errorf("%s: unexpected error: %w", fatal, errL)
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
		return nil, nil, fmt.Errorf("%s: connect mongo: %w", fatal, errS)
	}

	ctxP, cancel := context.WithTimeout(ctxMain, defaultTimeout)
	defer cancel()
	if errP := mclient.Ping(ctxP, readpref.Primary()); errP != nil {
		_ = closeMongo()
		return nil, nil, fmt.Errorf("%s: ping MongoDB failed: %w", fatal, errP)
	}

	log.Printf("%v: + MongoDB connection established", time.Now().Unix())
	repo := new(GoroutineRepo{
		MngColl: mclient.Database(cfgMng.database).Collection("goroutines"),
	})

	return repo, closeMongo, nil
}
