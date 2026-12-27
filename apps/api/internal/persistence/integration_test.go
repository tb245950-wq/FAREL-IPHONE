package persistence

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"vulnsight/api/internal/migrations"
)

func testID(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func execSQL(t *testing.T, db *gorm.DB, query string, args ...any) {
	t.Helper()
	if err := db.Exec(query, args...).Error; err != nil {
		t.Fatalf("fixture statement failed: %v", MapDBError(err))
	}
}

func rejectSQL(t *testing.T, db *gorm.DB, kind DBErrorKind, query string, args ...any) {
	t.Helper()
	execSQL(t, db, "SAVEPOINT negative_case")
	err := MapDBError(db.Exec(query, args...).Error)
	var dbErr *DBError
	if !errors.As(err, &dbErr) || dbErr.Kind != kind {
		t.Errorf("expected %s, got %v", kind, err)
	}
	execSQL(t, db, "ROLLBACK TO SAVEPOINT negative_case")
	execSQL(t, db, "RELEASE SAVEPOINT negative_case")
}

func TestPostgres17Integrity(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for isolated PostgreSQL 17 tests")
	}
	if !strings.Contains(dsn, "phase02") {
		t.Fatal("refusing integration test outside a phase02 database")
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
	var version int
	if err := db.Raw("SELECT current_setting('server_version_num')::integer").Scan(&version).Error; err != nil || version/10000 != 17 {
		t.Fatalf("PostgreSQL 17 required, version=%d, err=%v", version, err)
	}
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.UpContext(context.Background(), sqlDB, "."); err != nil {
		t.Fatal(err)
	}
	assertModelColumns(t, db)
	rollbackMarker := errors.New("synthetic rollback probe")
	if err := New(db).InTenantTransaction(context.Background(), testID(1), func(scope *TenantTx) error {
		if err := scope.db.Exec("INSERT INTO organizations (id,name) VALUES (?,?)", testID(999), "SYNTHETIC rollback probe").Error; err != nil {
			return err
		}
		return rollbackMarker
	}); !errors.Is(err, rollbackMarker) {
		t.Fatalf("transaction returned %v", err)
	}
	var rolledBack int64
	if err := db.Table("organizations").Where("id = ?", testID(999)).Count(&rolledBack).Error; err != nil || rolledBack != 0 {
		t.Fatalf("transaction rollback failed: rows=%d err=%v", rolledBack, err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()

	execSQL(t, tx, "INSERT INTO organizations (id,name) VALUES (?,?),(?,?)", testID(1), "Synthetic A", testID(2), "Synthetic B")
	execSQL(t, tx, "INSERT INTO users (id,email,password_hash) VALUES (?,?,?),(?,?,?)", testID(3), "analyst-a.invalid@example.test", "synthetic-no-login", testID(4), "analyst-b.invalid@example.test", "synthetic-no-login")
	execSQL(t, tx, "INSERT INTO organization_members (organization_id,user_id) VALUES (?,?),(?,?)", testID(1), testID(3), testID(2), testID(4))
	execSQL(t, tx, "INSERT INTO roles (id,name) VALUES (?,?)", testID(5), "Security Analyst")
	execSQL(t, tx, "INSERT INTO member_roles (organization_id,user_id,role_id) VALUES (?,?,?)", testID(1), testID(3), testID(5))
	rejectSQL(t, tx, InvalidLink, "INSERT INTO member_roles (organization_id,user_id,role_id) VALUES (?,?,?)", testID(2), testID(3), testID(5))
	execSQL(t, tx, "INSERT INTO assets (id,organization_id,name,kind) VALUES (?,?,?,?),(?,?,?,?)", testID(10), testID(1), "Synthetic asset A", "web", testID(11), testID(2), "Synthetic asset B", "web")
	execSQL(t, tx, "INSERT INTO targets (id,organization_id,asset_id,name,base_url,status) VALUES (?,?,?,?,?,?),(?,?,?,?,?,?)", testID(12), testID(1), testID(10), "A", "https://a.example.test", "authorized", testID(13), testID(2), testID(11), "B", "https://b.example.test", "authorized")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO targets (id,organization_id,asset_id,name,base_url,status) VALUES (?,?,?,?,?,?)", testID(90), testID(1), testID(11), "bad", "https://bad.example.test", "draft")
	execSQL(t, tx, "INSERT INTO target_scopes (id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until) VALUES (?,?,?,?,?,now()-interval '1 day',now()+interval '1 day')", testID(14), testID(1), testID(12), "synthetic sandbox", "synthetic authorization")
	execSQL(t, tx, "INSERT INTO assessments (id,organization_id,target_id,scope_id,status) VALUES (?,?,?,?,?)", testID(15), testID(1), testID(12), testID(14), "active")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO assessments (id,organization_id,target_id,scope_id,status) VALUES (?,?,?,?,?)", testID(91), testID(2), testID(13), testID(14), "draft")
	execSQL(t, tx, "INSERT INTO assessment_runs (id,organization_id,assessment_id,target_id,run_kind,status,source_tool) VALUES (?,?,?,?,?,?,?),(?,?,?,?,?,?,?)", testID(16), testID(1), testID(15), testID(12), "initial", "succeeded", "synthetic import", testID(17), testID(1), testID(15), testID(12), "reassessment", "succeeded", "synthetic import")
	execSQL(t, tx, "INSERT INTO assessment_results (id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES (?,?,?,?,?,?,?),(?,?,?,?,?,?,?)", testID(18), testID(1), testID(16), testID(12), "synthetic://initial", "synthetic-digest-1", "test-v1", testID(19), testID(1), testID(17), testID(12), "synthetic://reassessment", "synthetic-digest-2", "test-v1")
	execSQL(t, tx, "INSERT INTO vulnerability_definitions (id,organization_id,namespace,identifier,title) VALUES (?,?,?,?,?),(?,?,?,?,?)", testID(20), testID(1), "synthetic", "VULN-A", "Synthetic A", testID(21), testID(1), "synthetic", "VULN-B", "Synthetic B")
	execSQL(t, tx, "INSERT INTO findings (id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES (?,?,?,?,?,?,?,?,?,?,now(),now()),(?,?,?,?,?,?,?,?,?,?,now(),now())", testID(22), testID(1), testID(12), testID(20), "Synthetic A", "https://a.example.test/a", "v1", "synthetic-fp-a", "open", "high", testID(23), testID(1), testID(12), testID(21), "Synthetic B", "https://a.example.test/b", "v1", "synthetic-fp-b", "open", "medium")
	execSQL(t, tx, "INSERT INTO finding_occurrences (id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES (?,?,?,?,?,?,now())", testID(24), testID(1), testID(22), testID(12), testID(18), "synthetic-record-a")
	rejectSQL(t, tx, Conflict, "INSERT INTO finding_occurrences (id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES (?,?,?,?,?,?,now())", testID(92), testID(1), testID(22), testID(12), testID(18), "synthetic-record-a")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO finding_occurrences (id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES (?,?,?,?,?,?,now())", testID(93), testID(2), testID(22), testID(13), testID(18), "synthetic-record-b")
	execSQL(t, tx, "INSERT INTO risk_assessments (id,organization_id,finding_id,assessed_by,methodology_version) VALUES (?,?,?,?,?),(?,?,?,?,?)", testID(25), testID(1), testID(22), testID(3), "synthetic-v1", testID(26), testID(1), testID(23), testID(3), "synthetic-v1")
	execSQL(t, tx, "INSERT INTO ml_models (id,model_name,model_version,feature_schema_version,artifact_digest) VALUES (?,?,?,?,?)", testID(27), "mock-only", "test-v1", "test-v1", "synthetic-digest")
	execSQL(t, tx, "INSERT INTO ml_predictions (id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES (?,?,?,?,?,?,?::jsonb,?,now())", testID(28), testID(1), testID(25), testID(22), testID(27), testID(80), "{}", "P2")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO ml_predictions (id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES (?,?,?,?,?,?,?::jsonb,?,now())", testID(94), testID(1), testID(25), testID(23), testID(27), testID(81), "{}", "P2")
	rejectSQL(t, tx, InvalidValue, "INSERT INTO ml_predictions (id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES (?,?,?,?,?,?,?::jsonb,?,now())", testID(95), testID(1), testID(25), testID(22), testID(27), testID(82), "{}", "P9")
	execSQL(t, tx, "INSERT INTO priority_decisions (id,organization_id,finding_id,prediction_id,decided_by,priority,reason) VALUES (?,?,?,?,?,?,?),(?,?,?,?,?,?,?)", testID(29), testID(1), testID(22), testID(28), testID(3), "P2", "synthetic acceptance", testID(30), testID(1), testID(23), nil, testID(3), "P3", "synthetic manual decision")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO priority_decisions (id,organization_id,finding_id,prediction_id,decided_by,priority,reason) VALUES (?,?,?,?,?,?,?)", testID(96), testID(1), testID(23), testID(28), testID(3), "P1", "bad binding")
	rejectSQL(t, tx, InvalidValue, "INSERT INTO priority_decisions (id,organization_id,finding_id,prediction_id,decided_by,priority,reason) VALUES (?,?,?,?,?,?,?)", testID(102), testID(1), testID(23), nil, testID(3), "P9", "invalid priority")
	execSQL(t, tx, "INSERT INTO remediation_tasks (id,organization_id,finding_id,assignee_id,status) VALUES (?,?,?,?,?),(?,?,?,?,?)", testID(31), testID(1), testID(22), testID(3), "submitted", testID(32), testID(1), testID(22), testID(3), "submitted")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO remediation_tasks (id,organization_id,finding_id,assignee_id,status) VALUES (?,?,?,?,?)", testID(97), testID(1), testID(22), testID(4), "open")
	execSQL(t, tx, "INSERT INTO assessment_runs (id,organization_id,assessment_id,target_id,run_kind,status,source_tool) VALUES (?,?,?,?,?,?,?)", testID(35), testID(1), testID(15), testID(12), "reassessment", "succeeded", "synthetic import")
	execSQL(t, tx, "INSERT INTO assessment_results (id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES (?,?,?,?,?,?,?)", testID(36), testID(1), testID(35), testID(12), "synthetic://reassessment-2", "synthetic-digest-3", "test-v1")
	execSQL(t, tx, "INSERT INTO remediation_task_assessment_runs (organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES (?,?,?,?,?,?),(?,?,?,?,?,?)", testID(1), testID(31), testID(17), testID(22), testID(12), "synthetic coverage A", testID(1), testID(32), testID(17), testID(22), testID(12), "synthetic coverage B")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO remediation_task_assessment_runs (organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES (?,?,?,?,?,?)", testID(1), testID(31), testID(16), testID(22), testID(12), "initial run is not reassessment")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO remediation_task_assessment_runs (organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES (?,?,?,?,?,?)", testID(1), testID(31), testID(35), testID(23), testID(12), "wrong finding")
	execSQL(t, tx, "INSERT INTO verifications (id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)", testID(33), testID(1), testID(22), testID(12), testID(31), testID(17), testID(19), "synthetic://verification", "synthetic-evidence-digest", testID(3), "passed", "synthetic evidence reviewed")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO verifications (id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)", testID(98), testID(1), testID(23), testID(12), testID(31), testID(17), testID(19), "synthetic://wrong", "digest", testID(3), "passed", "wrong finding")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO verifications (id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)", testID(99), testID(1), testID(22), testID(12), testID(31), testID(17), testID(18), "synthetic://wrong", "digest", testID(3), "passed", "wrong run result")
	rejectSQL(t, tx, InvalidLink, "INSERT INTO verifications (id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)", testID(101), testID(1), testID(22), testID(12), testID(31), testID(35), testID(36), "synthetic://uncovered", "digest", testID(3), "passed", "no task coverage")
	rejectSQL(t, tx, InvalidValue, "UPDATE findings SET status = 'closed' WHERE id = ?", testID(22))
	rejectSQL(t, tx, InvalidValue, "UPDATE findings SET status = 'verified' WHERE id = ?", testID(22))
	execSQL(t, tx, "UPDATE findings SET status = 'pending_verification' WHERE id = ?", testID(22))
	execSQL(t, tx, "UPDATE findings SET status = 'verified' WHERE id = ?", testID(22))
	execSQL(t, tx, "UPDATE findings SET status = 'closed' WHERE id = ?", testID(22))
	rejectSQL(t, tx, InvalidValue, "INSERT INTO findings (id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,first_seen_at,last_seen_at) VALUES (?,?,?,?,?,?,?,?,?,now(),now())", testID(100), testID(1), testID(12), testID(20), "bad", "https://a.example.test/bad", "v1", "bad-status", "resolved")
	rejectSQL(t, tx, InvalidValue, "UPDATE ml_predictions SET predicted_priority = 'P1' WHERE id = ?", testID(28))
	store := New(tx)
	if err := store.InTenantTransaction(context.Background(), testID(1), func(scope *TenantTx) error {
		finding, err := scope.FindingByID(testID(22))
		if err != nil || finding.Status != "closed" {
			return fmt.Errorf("expected tenant A finding, got status=%q err=%v", finding.Status, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.InTenantTransaction(context.Background(), testID(2), func(scope *TenantTx) error {
		_, err := scope.FindingByID(testID(22))
		var dbErr *DBError
		if !errors.As(err, &dbErr) || dbErr.Kind != NotFound {
			return fmt.Errorf("expected tenant-isolated not found, got %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := tx.Model(&Finding{}).Where("organization_id = ?", testID(1)).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("fixture findings count=%d err=%v", count, err)
	}
}

func assertModelColumns(t *testing.T, db *gorm.DB) {
	t.Helper()
	models := []any{
		&Organization{}, &User{}, &OrganizationMember{}, &Role{}, &Permission{},
		&RolePermission{}, &MemberRole{}, &Session{}, &Asset{}, &Target{},
		&TargetScope{}, &Assessment{}, &AssessmentRun{}, &AssessmentResult{},
		&VulnerabilityDefinition{}, &Finding{}, &FindingOccurrence{}, &VulnerabilityReference{},
		&RiskAssessment{}, &RiskFactorValue{}, &MLModel{}, &MLPrediction{}, &PriorityDecision{},
		&RemediationTask{}, &RemediationTaskAssessmentRun{}, &RemediationUpdate{},
		&RemediationEvidence{}, &Verification{}, &FindingStatusHistory{}, &AuditLog{}, &OutboxEvent{},
	}
	for _, model := range models {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(model); err != nil {
			t.Fatal(err)
		}
		var columns []string
		if err := db.Raw("SELECT column_name FROM information_schema.columns WHERE table_schema = 'public' AND table_name = ?", stmt.Schema.Table).Scan(&columns).Error; err != nil {
			t.Fatal(err)
		}
		if len(columns) != len(stmt.Schema.FieldsByDBName) {
			t.Errorf("%s: model has %d columns, DB has %d", stmt.Schema.Table, len(stmt.Schema.FieldsByDBName), len(columns))
		}
		for _, column := range columns {
			if _, ok := stmt.Schema.FieldsByDBName[column]; !ok {
				t.Errorf("%s: missing model column %s", stmt.Schema.Table, column)
			}
		}
	}
}
