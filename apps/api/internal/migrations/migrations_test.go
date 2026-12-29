package migrations

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestUpgradeFromFoundation(t *testing.T) {
	dsn := os.Getenv("TEST_UPGRADE_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_UPGRADE_DATABASE_URL is required")
	}
	if !strings.Contains(dsn, "phase02_upgrade") {
		t.Fatal("refusing upgrade test outside a phase02_upgrade database")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("test database unavailable")
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	goose.SetBaseFS(FS)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	version, err := goose.GetDBVersionContext(ctx, sqlDB)
	if err != nil || version != 0 {
		t.Fatalf("fresh isolated database required, version=%d err=%v", version, err)
	}
	if err := goose.UpToContext(ctx, sqlDB, ".", 1); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'findings'").Scan(&count).Error; err != nil || count != 0 {
		t.Fatalf("foundation unexpectedly has domain tables: count=%d err=%v", count, err)
	}
	if err := goose.UpToContext(ctx, sqlDB, ".", 5); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpToContext(ctx, sqlDB, ".", 5); err != nil {
		t.Fatalf("repeat migration failed: %v", err)
	}
	version, err = goose.GetDBVersionContext(ctx, sqlDB)
	if err != nil || version != 5 {
		t.Fatalf("expected Goose version 5, got %d err=%v", version, err)
	}
	if err := goose.DownContext(ctx, sqlDB, "."); err == nil {
		t.Fatal("destructive Goose down unexpectedly succeeded")
	}
	version, err = goose.GetDBVersionContext(ctx, sqlDB)
	if err != nil || version != 5 {
		t.Fatalf("failed down changed Goose version: %d err=%v", version, err)
	}
}
