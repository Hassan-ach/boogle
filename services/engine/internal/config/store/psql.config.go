package store

import "github.com/Hassan-ach/boogle/services/engine/internal/util"

type PsqlConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string

	MaxConns int
	MaxIdle  int

	MaxOpenConns int
	MaxIdleConns int

	SSLMode string
}

func NewDatabaseConfig() PsqlConfig {
	return PsqlConfig{
		Host:         util.GetWithDefault("PG_HOST", "localhost"),
		Port:         util.GetIntWithDefault("PG_PORT", 5432),
		User:         util.GetWithDefault("PG_USER", "admin"),
		Password:     util.GetWithDefault("PG_PASSWORD", "1234"),
		DBName:       util.GetWithDefault("PG_DBNAME", "se"),
		MaxOpenConns: util.GetIntWithDefault("PG_MAX_OPEN_CONNS", 20),
		MaxIdleConns: util.GetIntWithDefault("PG_MAX_IDLE_CONNS", 20),
		SSLMode:      util.GetWithDefault("PG_SSLMODE", "disable"),
	}
}
