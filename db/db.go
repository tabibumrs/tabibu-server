package db

import (
	"database/sql"
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	_ "modernc.org/sqlite"
)

// DB holds the primary ORM connection (Postgres) and an always-present local
// SQLite handle used for the offline queue and future caching layers.
type DB struct {
	ORM    *gorm.DB
	SQLite *sql.DB
}

func Connect(cfg config.DBConfig) (*DB, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("db: DB_URL is required")
	}

	orm, err := gorm.Open(gormpostgres.Open(cfg.URL), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("db: connect postgres: %w", err)
	}

	// SQLite is always opened alongside the primary connection — it serves as
	// the offline queue store and future local caching layer.
	if cfg.SQLitePath == "" {
		return nil, fmt.Errorf("db: DB_SQLITE_PATH is required")
	}
	sqliteDB, err := sql.Open("sqlite", cfg.SQLitePath)
	if err != nil {
		return nil, fmt.Errorf("db: open sqlite: %w", err)
	}
	sqliteDB.SetMaxOpenConns(1)

	return &DB{ORM: orm, SQLite: sqliteDB}, nil
}

func (d *DB) Close() {
	if sqlDB, err := d.ORM.DB(); err == nil {
		sqlDB.Close()
	}
	if d.SQLite != nil {
		d.SQLite.Close()
	}
}
