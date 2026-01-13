package db

import (
	"dnscert/internal/config"
	"dnscert/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() error {
	var err error
	DB, err = gorm.Open(sqlite.Open(config.Cfg.DBPath), &gorm.Config{})
	if err != nil {
		return err
	}
	return DB.AutoMigrate(&models.DNSProvider{}, &models.DNSRecord{}, &models.Certificate{})
}
