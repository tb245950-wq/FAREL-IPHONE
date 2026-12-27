package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vulnsight/api/internal/config"
	"vulnsight/api/internal/migrations"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		log.Error("invalid configuration", "error", err)
		os.Exit(1)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Error("database connection failed")
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Error("database handle unavailable")
		os.Exit(1)
	}
	defer sqlDB.Close()
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Error("migration dialect unavailable")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := goose.UpContext(ctx, sqlDB, "."); err != nil {
		log.Error("migration failed")
		os.Exit(1)
	}
	log.Info("migrations applied")
}
