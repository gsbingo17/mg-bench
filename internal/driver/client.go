package driver

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"

	"github.com/test-mars/mars-bench/internal/config"
)

type Client struct {
	mongo    *mongo.Client
	database string
}

func Connect(ctx context.Context, cfg config.ConnectionConfig) (*Client, error) {
	connectTimeout := parseDuration(cfg.ConnectTimeout, 10*time.Second)
	socketTimeout := parseDuration(cfg.SocketTimeout, 30*time.Second)
	maxConnIdleTime := parseDuration(cfg.MaxConnIdleTime, 0)
	minPoolSize := uint64(cfg.MinPoolSize)
	if minPoolSize == 0 {
		minPoolSize = 10
	}
	maxPoolSize := uint64(cfg.MaxPoolSize)
	if maxPoolSize == 0 {
		maxPoolSize = 200
	}

	opts := options.Client().
		ApplyURI(cfg.URI).
		SetConnectTimeout(connectTimeout).
		SetTimeout(socketTimeout).
		SetMinPoolSize(minPoolSize).
		SetMaxPoolSize(maxPoolSize)
	if maxConnIdleTime > 0 {
		opts.SetMaxConnIdleTime(maxConnIdleTime)
	}

	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	return &Client{
		mongo:    client,
		database: cfg.Database,
	}, nil
}

func (c *Client) Collection(name string) *mongo.Collection {
	return c.mongo.Database(c.database).Collection(name)
}

func (c *Client) Disconnect(ctx context.Context) error {
	return c.mongo.Disconnect(ctx)
}

func parseDuration(s string, fallback time.Duration) time.Duration {
	if s == "" {
		return fallback
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return d
}
