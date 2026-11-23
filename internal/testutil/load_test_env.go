package testutil

import "os"

func LoadTestEnv() {
	os.Setenv("DATABASE_URL", "postgres://charlie@localhost:5432/canonical_go_test?sslmode=disable")
	os.Setenv("DB_CONNECT_TIMEOUT", "5s")
	os.Setenv("DB_MAX_CONN_LIFETIME", "1h")
	os.Setenv("DB_MAX_CONN_LIFETIME_JITTER", "5m")
	os.Setenv("DB_MAX_CONN_IDLE_TIME", "30m")
	os.Setenv("DB_PING_TIMEOUT", "2s")
	os.Setenv("DB_MAX_CONNS", "10")
	os.Setenv("DB_MIN_CONNS", "2")
	os.Setenv("DB_MIN_IDLE_CONNS", "1")
	os.Setenv("DB_HEALTH_CHECK_PERIOD", "1m")
	os.Setenv("SERVER_ADDR", ":8080")
	os.Setenv("SERVER_READ_TIMEOUT", "10s")
	os.Setenv("SERVER_READ_HEADER_TIMEOUT", "5s")
	os.Setenv("SERVER_WRITE_TIMEOUT", "30s")
	os.Setenv("SERVER_IDLE_TIMEOUT", "120s")
	os.Setenv("SERVER_MAX_HEADER_BYTES", "1048576")
	os.Setenv("SERVER_MAX_HEADER_VALUE_COUNT", "100")
	os.Setenv("SERVER_SHUTDOWN_TIMEOUT", "10s")
	os.Setenv("LOG_LEVEL", "0")
}
