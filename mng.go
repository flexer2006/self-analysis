package main

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func mngConnStr(hst, prt, db, src string) string {
	u := url.URL{
		Scheme: "mongodb",
		Host:   fmt.Sprintf("%s:%s", hst, prt),
		Path:   "/" + db,
		RawQuery: url.Values{
			"authSource":  {src},
			"retryWrites": {"true"},
		}.Encode(),
	}

	return u.String()
}

const (
	defaultTimeout = 5 * time.Second
)

func newMngClient(opts *options.ClientOptions) (*mongo.Client, func() error, error) {
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: connect MongoDB: %w", fatal, err)
	}

	cleanup := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
		defer cancel()
		return client.Disconnect(ctx)
	}

	return client, cleanup, nil
}
