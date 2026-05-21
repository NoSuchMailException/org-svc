package db

import (
	"example/org-svc/internal/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dns := "host=localhost user=user password=pass dbname=org sslmode=disable"

	conf, err := gorm.Open(postgres.Open(dns), &gorm.Config{})
	if err != nil {
		logger.Log.Error("failed to connect to database", "error", err)
	}

	DB = conf
	logger.Log.Info("Connected to PostgreSQL")
}
