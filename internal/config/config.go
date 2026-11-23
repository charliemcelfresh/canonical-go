package config

import (
	"log"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DB     *DB
	Server *Server
	Logger *Logger
}

func New() *Config {
	db := &DB{
		URL:                   mustStr("DATABASE_URL"),
		ConnectTimeout:        mustDuration("DB_CONNECT_TIMEOUT"),
		MaxConnLifetime:       mustDuration("DB_MAX_CONN_LIFETIME"),
		MaxConnLifetimeJitter: mustDuration("DB_MAX_CONN_LIFETIME_JITTER"),
		MaxConnIdleTime:       mustDuration("DB_MAX_CONN_IDLE_TIME"),
		PingTimeout:           mustDuration("DB_PING_TIMEOUT"),
		MaxConns:              mustInt32("DB_MAX_CONNS"),
		MinConns:              mustInt32("DB_MIN_CONNS"),
		MinIdleConns:          mustInt32("DB_MIN_IDLE_CONNS"),
		HealthCheckPeriod:     mustDuration("DB_HEALTH_CHECK_PERIOD"),
	}
	s := &Server{
		Addr:                mustStr("SERVER_ADDR"),
		ReadTimeout:         mustDuration("SERVER_READ_TIMEOUT"),
		ReadHeaderTimeout:   mustDuration("SERVER_READ_HEADER_TIMEOUT"),
		WriteTimeout:        mustDuration("SERVER_WRITE_TIMEOUT"),
		IdleTimeout:         mustDuration("SERVER_IDLE_TIMEOUT"),
		MaxHeaderBytes:      mustInt("SERVER_MAX_HEADER_BYTES"),
		MaxHeaderValueCount: mustInt("SERVER_MAX_HEADER_VALUE_COUNT"),
		ShutdownTimeout:     mustDuration("SERVER_SHUTDOWN_TIMEOUT"),
	}
	l := &Logger{Level: slog.Level(mustInt("LOG_LEVEL"))}

	return &Config{
		DB:     db,
		Server: s,
		Logger: l,
	}
}

func mustDuration(k string) time.Duration {
	d, err := time.ParseDuration(mustEnv(k))
	if err != nil {
		log.Fatalf("%s: %v", k, err)
	}
	return d
}

func mustInt32(k string) int32 {
	n, err := strconv.ParseInt(mustEnv(k), 10, 32)
	if err != nil {
		log.Fatalf("%s: %v", k, err)
	}
	return int32(n)
}

func mustInt(k string) int {
	n, err := strconv.Atoi(mustEnv(k))
	if err != nil {
		log.Fatalf("%s: %v", k, err)
	}
	return n
}

func mustStr(k string) string {
	return mustEnv(k)
}

func mustEnv(k string) string {
	v, ok := os.LookupEnv(k)
	if !ok || v == "" {
		log.Fatalf("missing env var: %s", k)
	}
	return v
}
