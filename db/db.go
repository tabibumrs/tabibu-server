package db

import (
	"fmt"

	"github.com/Nexus-Labs-254/Tabibu-Server/config"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type DB struct {
	ORM *gorm.DB
}

func Connect(cfg config.DBConfig) (*DB, error) {
	switch cfg.Driver {
	case "postgres", "":
		if cfg.URL == "" {
			return nil, fmt.Errorf("db: DB_URL is required")
		}
		orm, err := gorm.Open(gormpostgres.Open(cfg.URL), &gorm.Config{
			Logger: gormlogger.Default.LogMode(gormlogger.Silent),
		})
		if err != nil {
			return nil, fmt.Errorf("db: connect: %w", err)
		}
		return &DB{ORM: orm}, nil
	default:
		return nil, fmt.Errorf("db: unknown driver %q", cfg.Driver)
	}
}

func (d *DB) Close() {
	sqlDB, err := d.ORM.DB()
	if err != nil {
		return
	}
	sqlDB.Close()
}
