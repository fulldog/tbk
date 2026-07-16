package database

import (
	"tbk/internal/config"
	"tbk/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if cfg.AutoMigrate {
		if err := db.AutoMigrate(
			&model.User{},
			&model.CommissionDetail{},
			&model.PlatformAccount{},
			&model.SearchLog{},
		); err != nil {
			return nil, err
		}
	}
	return db, nil
}
