package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"vulnsight/api/internal/config"
)

// Run with the dedicated database bootstrap credential, never from the API process.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("invalid bootstrap database configuration")
	}
	migratePassword, appPassword := os.Getenv("MIGRATION_DB_PASSWORD"), os.Getenv("APP_DB_PASSWORD")
	if len(migratePassword) < 24 || len(appPassword) < 24 || migratePassword == appPassword {
		log.Fatal("distinct migration and runtime passwords of at least 24 characters are required")
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer db.Close()
	var super bool
	if db.QueryRow("SELECT rolsuper FROM pg_roles WHERE rolname=current_user").Scan(&super) != nil || !super {
		log.Fatal("bootstrap database role must be superuser")
	}
	tx, err := db.Begin()
	if err != nil {
		log.Fatal("database unavailable")
	}
	defer tx.Rollback()
	for _, role := range []struct{ name, password string }{{"vulnsight_migrate", migratePassword}, {"vulnsight_app", appPassword}} {
		var exists bool
		if tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname=$1)", role.name).Scan(&exists) != nil {
			log.Fatal("role inspection failed")
		}
		if !exists {
			if _, err = tx.Exec("CREATE ROLE " + role.name + " LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS"); err != nil {
				log.Fatal("role creation failed")
			}
		}
		var command string
		if tx.QueryRow("SELECT format('ALTER ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD %L',$1::text,$2::text)", role.name, role.password).Scan(&command) != nil {
			log.Fatal("role password statement construction failed")
		}
		if _, err = tx.Exec(command); err != nil {
			log.Fatal("role password update failed")
		}
		if tx.QueryRow("SELECT format('GRANT CONNECT ON DATABASE %I TO %I',current_database(),$1::text)", role.name).Scan(&command) != nil {
			log.Fatal("role database grant construction failed")
		}
		if _, err = tx.Exec(command); err != nil {
			log.Fatal("role database grant failed")
		}
	}
	if _, err = tx.Exec("ALTER SCHEMA public OWNER TO vulnsight_migrate"); err != nil {
		log.Fatal("schema ownership transfer failed")
	}
	rows, err := tx.Query("SELECT format('ALTER TABLE public.%I OWNER TO vulnsight_migrate',tablename) FROM pg_tables WHERE schemaname='public'")
	if err != nil {
		log.Fatal("table inspection failed")
	}
	commands := make([]string, 0)
	for rows.Next() {
		var command string
		if rows.Scan(&command) != nil {
			log.Fatal("table inspection failed")
		}
		commands = append(commands, command)
	}
	rows.Close()
	for _, command := range commands {
		if _, err = tx.Exec(command); err != nil {
			log.Fatal("table ownership transfer failed")
		}
	}
	rows, err = tx.Query("SELECT format('ALTER FUNCTION public.%I(%s) OWNER TO vulnsight_migrate',p.proname,pg_get_function_identity_arguments(p.oid)) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname='public' AND p.prokind='f'")
	if err != nil {
		log.Fatal("function inspection failed")
	}
	commands = commands[:0]
	for rows.Next() {
		var command string
		if rows.Scan(&command) != nil {
			log.Fatal("function inspection failed")
		}
		commands = append(commands, command)
	}
	rows.Close()
	for _, command := range commands {
		if _, err = tx.Exec(command); err != nil {
			log.Fatal("function ownership transfer failed")
		}
	}
	if _, err = tx.Exec("GRANT USAGE ON SCHEMA public TO vulnsight_app"); err != nil {
		log.Fatal("runtime grant failed")
	}
	var hasAuth bool
	if tx.QueryRow("SELECT to_regclass('public.auth_audit_events') IS NOT NULL").Scan(&hasAuth) != nil {
		log.Fatal("schema inspection failed")
	}
	if hasAuth {
		grants := []string{
			"GRANT SELECT ON organizations,users,organization_members,roles,permissions,role_permissions,member_roles,sessions,invitations,password_resets,auth_audit_events,audit_logs TO vulnsight_app",
			"GRANT INSERT ON users,organization_members,member_roles,roles,role_permissions,sessions,invitations,password_resets,auth_audit_events,audit_logs TO vulnsight_app",
			"GRANT UPDATE(password_hash) ON users TO vulnsight_app",
			"GRANT UPDATE(active) ON organization_members TO vulnsight_app",
			"GRANT UPDATE(name,description,status) ON roles TO vulnsight_app",
			"GRANT DELETE ON member_roles,role_permissions TO vulnsight_app",
			"GRANT UPDATE(last_seen_at,revoked_at) ON sessions TO vulnsight_app",
			"GRANT UPDATE(accepted_at) ON invitations TO vulnsight_app",
			"GRANT UPDATE(consumed_at) ON password_resets TO vulnsight_app",
		}
		var hasPhase04 bool
		if tx.QueryRow("SELECT to_regclass('public.finding_annotations') IS NOT NULL").Scan(&hasPhase04) != nil {
			log.Fatal("Phase 04 schema inspection failed")
		}
		if hasPhase04 {
			grants = append(grants,
				"GRANT SELECT ON assets,targets,target_scopes,assessments,assessment_runs,assessment_results,vulnerability_definitions,findings,finding_occurrences,vulnerability_references,finding_status_history,finding_annotations,remediation_tasks TO vulnsight_app",
				"GRANT INSERT ON assets,targets,target_scopes,assessments,assessment_runs,assessment_results,vulnerability_definitions,findings,finding_occurrences,vulnerability_references,finding_status_history,finding_annotations TO vulnsight_app",
				"GRANT UPDATE(name,kind,status) ON assets TO vulnsight_app",
				"GRANT UPDATE(name,base_url,status,version) ON targets TO vulnsight_app",
				"GRANT UPDATE(status,approved_by,approved_at,revoked_by,revoked_at) ON target_scopes TO vulnsight_app",
				"GRANT UPDATE(status) ON assessments TO vulnsight_app",
				"GRANT UPDATE(last_seen_at,version) ON findings TO vulnsight_app",
			)
		}
		var hasPhase05 bool
		if tx.QueryRow("SELECT to_regclass('public.finding_context_evidence') IS NOT NULL").Scan(&hasPhase05) != nil {
			log.Fatal("Phase 05 schema inspection failed")
		}
		if hasPhase05 {
			grants = append(grants,
				"GRANT SELECT ON asset_context_history,finding_context_evidence,finding_analyst_severity,risk_assessments,risk_factor_values,priority_decisions,ml_models,ml_predictions TO vulnsight_app",
				"GRANT INSERT ON asset_context_history,finding_context_evidence,finding_analyst_severity,risk_assessments,risk_factor_values,priority_decisions TO vulnsight_app",
				"GRANT INSERT ON ml_predictions TO vulnsight_app",
				"GRANT UPDATE(criticality,exposure) ON assets TO vulnsight_app",
			)
		}
		var hasPhase06 bool
		if tx.QueryRow("SELECT to_regclass('public.remediation_task_events') IS NOT NULL").Scan(&hasPhase06) != nil {
			log.Fatal("Phase 06 schema inspection failed")
		}
		if hasPhase06 {
			grants = append(grants,
				"GRANT SELECT ON remediation_tasks,remediation_task_events,remediation_submissions,remediation_updates,remediation_evidence,remediation_task_assessment_runs,reassessment_observations,verifications TO vulnsight_app",
				"GRANT INSERT ON remediation_tasks,remediation_task_events,remediation_submissions,remediation_updates,remediation_evidence,remediation_task_assessment_runs,reassessment_observations,verifications TO vulnsight_app",
				"GRANT UPDATE(assignee_id,status,version) ON remediation_tasks TO vulnsight_app",
				"GRANT UPDATE(status) ON findings TO vulnsight_app",
			)
		}
		for _, grant := range grants {
			if _, err = tx.Exec(grant); err != nil {
				log.Fatal("runtime grant failed")
			}
		}
	}
	if err = tx.Commit(); err != nil {
		log.Fatal("database role changes failed")
	}
	log.Print("database roles provisioned; rerun after migrations to refresh runtime grants")
}
