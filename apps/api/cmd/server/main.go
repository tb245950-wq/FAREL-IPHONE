package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vulnsight/api/internal/config"
	"vulnsight/api/internal/httpapi"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.LoadRuntime()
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
	var super, createDB, createRole, bypassRLS, ownsTables, schemaCreate, databaseCreate bool
	err = sqlDB.QueryRow("SELECT rolsuper,rolcreatedb,rolcreaterole,rolbypassrls FROM pg_roles WHERE rolname=current_user").Scan(&super, &createDB, &createRole, &bypassRLS)
	if err != nil {
		log.Error("runtime database role unavailable")
		os.Exit(1)
	}
	err = sqlDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_tables WHERE schemaname='public' AND tableowner=current_user)").Scan(&ownsTables)
	if err == nil {
		err = sqlDB.QueryRow("SELECT has_schema_privilege(current_user,'public','CREATE'),has_database_privilege(current_user,current_database(),'CREATE')").Scan(&schemaCreate, &databaseCreate)
	}
	if err != nil || super || createDB || createRole || bypassRLS || ownsTables || schemaCreate || databaseCreate {
		log.Error("runtime database role has unsafe privileges")
		os.Exit(1)
	}

	gin.SetMode(gin.ReleaseMode)
	router := httpapi.NewRouter(sqlDB.PingContext, log)
	httpapi.NewAuthAPI(sqlDB, cfg.Origin, cfg.MailDir, cfg.SecureCookie, cfg.LoginFailureLimit, cfg.LoginWindowMinutes).Register(router)
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("server shutdown failed", "error", err)
		}
	}()
	log.Info("api listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server stopped unexpectedly", "error", err)
		os.Exit(1)
	}
}
