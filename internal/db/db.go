package db

import (
	"context"
	"log"

	"github.com/charliemcelfresh/canonical-go/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func New(c *config.Config) *DB {
	poolCfg, err := pgxpool.ParseConfig(c.DB.URL)
	if err != nil {
		log.Fatalf("db.New: parse config: %v", err)
	}

	poolCfg.ConnConfig.ConnectTimeout = c.DB.ConnectTimeout
	poolCfg.HealthCheckPeriod = c.DB.HealthCheckPeriod
	poolCfg.MaxConnLifetime = c.DB.MaxConnLifetime
	poolCfg.MaxConnLifetimeJitter = c.DB.MaxConnLifetimeJitter
	poolCfg.MaxConnIdleTime = c.DB.MaxConnIdleTime
	poolCfg.PingTimeout = c.DB.PingTimeout
	poolCfg.MaxConns = c.DB.MaxConns
	poolCfg.MinConns = c.DB.MinConns
	poolCfg.MinIdleConns = c.DB.MinIdleConns

	ctx, cancel := context.WithTimeout(context.Background(), c.DB.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatalf("db.New: create pool: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db.New: ping: %v", err)
	}

	return &DB{Pool: pool}
}
