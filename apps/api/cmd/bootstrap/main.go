package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"vulnsight/api/internal/auth"
	"vulnsight/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("invalid migration database configuration")
	}
	email := strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_EMAIL")))
	name := strings.TrimSpace(os.Getenv("BOOTSTRAP_ORG_NAME"))
	path := os.Getenv("BOOTSTRAP_PASSWORD_FILE")
	if len(email) > 254 || !strings.Contains(email, "@") || name == "" || len(name) > 200 || path == "" {
		log.Fatal("bootstrap email, organization name and password file are required")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 || info.Size() > 1024 {
		log.Fatal("bootstrap password file must be mode 0600 and at most 1024 bytes")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("bootstrap password unavailable")
	}
	password := strings.TrimSuffix(string(data), "\n")
	if !auth.ValidPassword(password) {
		log.Fatal("bootstrap password does not meet policy")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatal("bootstrap password hashing failed")
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer tx.Rollback()
	var orgID, userID, roleID string
	if err = tx.QueryRow("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", name).Scan(&orgID); err != nil {
		log.Fatal("bootstrap organization failed")
	}
	if err = tx.QueryRow("INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", email, hash).Scan(&userID); err != nil {
		log.Fatal("bootstrap user failed")
	}
	if err = tx.QueryRow("SELECT id FROM roles WHERE system_defined AND name='Administrator'").Scan(&roleID); err != nil {
		log.Fatal("system Administrator role unavailable")
	}
	if _, err = tx.Exec("INSERT INTO organization_members(organization_id,user_id) VALUES($1,$2)", orgID, userID); err != nil {
		log.Fatal("bootstrap membership failed")
	}
	if _, err = tx.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3)", orgID, userID, roleID); err != nil {
		log.Fatal("bootstrap role assignment failed")
	}
	if _, err = tx.Exec("INSERT INTO auth_audit_events(organization_id,user_id,action,outcome) VALUES($1,$2,'bootstrap','success')", orgID, userID); err != nil {
		log.Fatal("bootstrap audit failed")
	}
	if err = tx.Commit(); err != nil {
		log.Fatal("bootstrap commit failed")
	}
	fmt.Printf("organization_id=%s user_id=%s\n", orgID, userID)
}
