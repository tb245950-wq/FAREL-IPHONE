-- Synthetic development fixture only. Apply only to a disposable Phase 02 database.
-- Password hashes are intentionally unusable; this fixture cannot authenticate users.
BEGIN;
INSERT INTO organizations (id,name) VALUES
 ('10000000-0000-4000-8000-000000000001','SYNTHETIC Organization A'),
 ('10000000-0000-4000-8000-000000000002','SYNTHETIC Organization B');
INSERT INTO users (id,email,password_hash) VALUES
 ('10000000-0000-4000-8000-000000000003','admin.synthetic@example.test','synthetic-no-login'),
 ('10000000-0000-4000-8000-000000000004','analyst.synthetic@example.test','synthetic-no-login'),
 ('10000000-0000-4000-8000-000000000005','developer.synthetic@example.test','synthetic-no-login');
INSERT INTO organization_members (organization_id,user_id) VALUES
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000003'),
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000004'),
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000005'),
 ('10000000-0000-4000-8000-000000000002','10000000-0000-4000-8000-000000000003');
INSERT INTO roles (id,name) VALUES
 ('10000000-0000-4000-8000-000000000006','Administrator'),
 ('10000000-0000-4000-8000-000000000007','Security Analyst'),
 ('10000000-0000-4000-8000-000000000008','Developer');
INSERT INTO member_roles (organization_id,user_id,role_id) VALUES
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000003','10000000-0000-4000-8000-000000000006'),
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000004','10000000-0000-4000-8000-000000000007'),
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000005','10000000-0000-4000-8000-000000000008');
INSERT INTO assets (id,organization_id,name,kind) VALUES
 ('10000000-0000-4000-8000-000000000010','10000000-0000-4000-8000-000000000001','SYNTHETIC asset A','web'),
 ('10000000-0000-4000-8000-000000000011','10000000-0000-4000-8000-000000000002','SYNTHETIC asset B','web');
INSERT INTO targets (id,organization_id,asset_id,name,base_url,status) VALUES
 ('10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000010','SYNTHETIC sandbox target A','https://sandbox-a.example.test','authorized'),
 ('10000000-0000-4000-8000-000000000013','10000000-0000-4000-8000-000000000002','10000000-0000-4000-8000-000000000011','SYNTHETIC sandbox target B','https://sandbox-b.example.test','draft');
INSERT INTO target_scopes (id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until) VALUES
 ('10000000-0000-4000-8000-000000000014','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000012','SYNTHETIC import-only scope','SYNTHETIC authorization reference',now()-interval '1 day',now()+interval '1 day');
INSERT INTO assessments (id,organization_id,target_id,scope_id,status) VALUES
 ('10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000014','completed');
INSERT INTO assessment_runs (id,organization_id,assessment_id,target_id,run_kind,status,source_tool) VALUES
 ('10000000-0000-4000-8000-000000000016','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000012','initial','succeeded','synthetic import'),
 ('10000000-0000-4000-8000-000000000017','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000015','10000000-0000-4000-8000-000000000012','reassessment','succeeded','synthetic import');
INSERT INTO assessment_results (id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES
 ('10000000-0000-4000-8000-000000000018','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000016','10000000-0000-4000-8000-000000000012','synthetic://report-initial','synthetic-report-digest-1','synthetic-parser-v1'),
 ('10000000-0000-4000-8000-000000000019','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000017','10000000-0000-4000-8000-000000000012','synthetic://report-reassessment','synthetic-report-digest-2','synthetic-parser-v1');
INSERT INTO vulnerability_definitions (id,organization_id,namespace,identifier,title) VALUES
 ('10000000-0000-4000-8000-000000000020','10000000-0000-4000-8000-000000000001','synthetic','SYN-001','SYNTHETIC vulnerability');
INSERT INTO findings (id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES
 ('10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000020','SYNTHETIC finding','https://sandbox-a.example.test/demo','v1','synthetic-fingerprint-1','pending_verification','medium',now()-interval '2 days',now());
INSERT INTO finding_occurrences (id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES
 ('10000000-0000-4000-8000-000000000022','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000018','synthetic-record-1',now()-interval '2 days');
INSERT INTO risk_assessments (id,organization_id,finding_id,assessed_by,methodology_version,cvss_score) VALUES
 ('10000000-0000-4000-8000-000000000023','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000004','synthetic-method-v1',5.0);
INSERT INTO risk_factor_values (id,organization_id,risk_assessment_id,factor_key,value_text,source) VALUES
 ('10000000-0000-4000-8000-000000000024','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000023','exposure','synthetic-internal','synthetic fixture');
INSERT INTO ml_models (id,model_name,model_version,feature_schema_version,artifact_digest) VALUES
 ('10000000-0000-4000-8000-000000000025','SYNTHETIC mock model','mock-v1','synthetic-v1','synthetic-no-artifact');
INSERT INTO ml_predictions (id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES
 ('10000000-0000-4000-8000-000000000026','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000023','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000025','10000000-0000-4000-8000-000000000027','{}'::jsonb,'P2',now());
INSERT INTO priority_decisions (id,organization_id,finding_id,prediction_id,decided_by,priority,reason) VALUES
 ('10000000-0000-4000-8000-000000000028','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000026','10000000-0000-4000-8000-000000000004','P2','SYNTHETIC analyst acceptance');
INSERT INTO remediation_tasks (id,organization_id,finding_id,assignee_id,status) VALUES
 ('10000000-0000-4000-8000-000000000029','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000005','submitted'),
 ('10000000-0000-4000-8000-000000000030','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000005','submitted');
INSERT INTO remediation_updates (id,organization_id,task_id,author_id,note) VALUES
 ('10000000-0000-4000-8000-000000000031','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000029','10000000-0000-4000-8000-000000000005','SYNTHETIC work note');
INSERT INTO remediation_evidence (id,organization_id,update_id,artifact_ref,content_digest) VALUES
 ('10000000-0000-4000-8000-000000000032','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000031','synthetic://remediation-evidence','synthetic-remediation-digest');
INSERT INTO remediation_task_assessment_runs (organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000029','10000000-0000-4000-8000-000000000017','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000012','SYNTHETIC per-task coverage A'),
 ('10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000030','10000000-0000-4000-8000-000000000017','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000012','SYNTHETIC per-task coverage B');
INSERT INTO verifications (id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale) VALUES
 ('10000000-0000-4000-8000-000000000033','10000000-0000-4000-8000-000000000001','10000000-0000-4000-8000-000000000021','10000000-0000-4000-8000-000000000012','10000000-0000-4000-8000-000000000029','10000000-0000-4000-8000-000000000017','10000000-0000-4000-8000-000000000019','synthetic://verification-evidence','synthetic-verification-digest','10000000-0000-4000-8000-000000000004','passed','SYNTHETIC analyst verification');
COMMIT;
