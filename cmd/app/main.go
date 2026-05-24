package main

import (
	apphttp "example/org-svc/internal/http"
	"example/org-svc/internal/http/handlers"
	"example/org-svc/internal/logger"
	"example/org-svc/internal/repository"
	"example/org-svc/internal/service"
	"fmt"
	"net/http"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	logger.Init()

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_USER", "postgres"),
		getEnv("DB_PASSWORD", "postgres"),
		getEnv("DB_NAME", "orgdb"),
		getEnv("DB_PORT", "5432"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Error("failed to connect database", "error", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Log.Error("failed to get sql.DB", "error", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Репозитории
	depRepo := repository.NewDepartmentRepository(db)
	empRepo := repository.NewEmployeeRepository(db)

	// Сервисы
	depService := service.NewDepartmentService(depRepo, empRepo)
	empService := service.NewEmployeeService(empRepo, depRepo)

	// Хендлеры
	depHandler := handlers.NewDepartmentHandler(depService, empService)

	// Роуты
	apphttp.RegisterRoutes(depHandler)

	addr := ":8080"
	logger.Log.Info("Server started on", "info", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		logger.Log.Error("server stopped", "error", err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
