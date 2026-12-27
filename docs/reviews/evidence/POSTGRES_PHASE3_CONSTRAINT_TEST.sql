\set ON_ERROR_STOP on
BEGIN;
DO $$
DECLARE
 oa uuid:=gen_random_uuid(); ob uuid:=gen_random_uuid(); u uuid:=gen_random_uuid(); ta uuid:=gen_random_uuid(); tb uuid:=gen_random_uuid(); tc uuid:=gen_random_uuid(); sa uuid:=gen_random_uuid(); sb uuid:=gen_random_uuid(); aa uuid:=gen_random_uuid(); ab uuid:=gen_random_uuid(); ra uuid:=gen_random_uuid(); rb uuid:=gen_random_uuid(); xa uuid:=gen_random_uuid(); xb uuid:=gen_random_uuid(); fa uuid:=gen_random_uuid(); fb uuid:=gen_random_uuid(); risk_a uuid:=gen_random_uuid(); model uuid:=gen_random_uuid(); pred uuid:=gen_random_uuid(); task_a uuid:=gen_random_uuid(); task_b uuid:=gen_random_uuid(); task_c uuid:=gen_random_uuid(); task_unlinked uuid:=gen_random_uuid();
BEGIN
 INSERT INTO organizations(id,name) VALUES (oa,'A'),(ob,'B');
 INSERT INTO users(id,email,password_hash) VALUES(u,'test@example.invalid','test');
 INSERT INTO organization_members(organization_id,user_id) VALUES(oa,u);
 INSERT INTO targets(id,organization_id,name,base_url,status) VALUES(ta,oa,'A1','https://a.invalid','authorized'),(tb,oa,'A2','https://b.invalid','authorized'),(tc,ob,'B1','https://c.invalid','authorized');
 INSERT INTO target_scopes(id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until) VALUES(sa,oa,ta,'/','ref',now(),now()+interval '1 day'),(sb,oa,tb,'/','ref',now(),now()+interval '1 day');
 INSERT INTO assessments(id,organization_id,target_id,scope_id,status) VALUES(aa,oa,ta,sa,'active'),(ab,oa,tb,sb,'active');
 INSERT INTO assessment_runs(id,organization_id,assessment_id,target_id,status,source_tool) VALUES(ra,oa,aa,ta,'succeeded','fixture'),(rb,oa,ab,tb,'succeeded','fixture');
 INSERT INTO assessment_results(id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES(xa,oa,ra,ta,'a','a','v1'),(xb,oa,rb,tb,'b','b','v1');
 INSERT INTO findings(id,organization_id,target_id,title,affected_endpoint,fingerprint_version,fingerprint,status,first_seen_at,last_seen_at) VALUES(fa,oa,ta,'a','/a','v1','a','open',now(),now()),(fb,oa,tb,'b','/b','v1','b','open',now(),now());
 INSERT INTO risk_assessments(id,organization_id,finding_id,assessed_by,methodology_version) VALUES(risk_a,oa,fa,u,'v1');
 INSERT INTO ml_models(id,model_name,model_version,feature_schema_version,artifact_digest) VALUES(model,'m','v1','v1','x');
 INSERT INTO ml_predictions(id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES(pred,oa,risk_a,fa,model,gen_random_uuid(),'{}','P1',now());
 INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) VALUES(task_a,oa,fa,u,'open'),(task_b,oa,fb,u,'open');
 INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) VALUES(task_c,oa,fa,u,'open'),(task_unlinked,oa,fa,u,'open');
 INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES(oa,task_a,ra,fa,ta,'scope A'),(oa,task_c,ra,fa,ta,'scope C');
 INSERT INTO verifications(id,organization_id,finding_id,target_id,task_id,run_id,verified_by,outcome,rationale) VALUES(gen_random_uuid(),oa,fa,ta,task_a,ra,u,'inconclusive','test');
 RAISE NOTICE 'PH3 positive multi-task links and linked verification accepted';
 BEGIN INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES(oa,task_b,ra,fb,tb,'bad'); RAISE EXCEPTION 'PH3 cross target unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PH3 cross target link rejected'; END;
 BEGIN INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES(oa,task_b,ra,fa,ta,'bad'); RAISE EXCEPTION 'PH3 cross finding unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PH3 cross finding link rejected'; END;
 BEGIN INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES(ob,task_a,ra,fa,ta,'bad'); RAISE EXCEPTION 'PH3 cross tenant unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PH3 cross tenant link rejected'; END;
 BEGIN INSERT INTO verifications(id,organization_id,finding_id,target_id,task_id,run_id,verified_by,outcome,rationale) VALUES(gen_random_uuid(),oa,fa,ta,task_unlinked,ra,u,'passed','bad'); RAISE EXCEPTION 'PH3 unlinked verification unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'PH3 unlinked verification rejected'; END;
 BEGIN INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note) VALUES(oa,task_a,ra,fa,ta,'duplicate'); RAISE EXCEPTION 'PH3 duplicate link unexpectedly accepted'; EXCEPTION WHEN unique_violation THEN RAISE NOTICE 'PH3 duplicate link rejected'; END;

 BEGIN INSERT INTO findings(id,organization_id,target_id,title,affected_endpoint,fingerprint_version,fingerprint,status,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),oa,tc,'x','/','v1','x','open',now(),now()); RAISE EXCEPTION 'DBT-01 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-01 cross tenant rejected'; END;
 BEGIN INSERT INTO assessments(id,organization_id,target_id,scope_id,status) VALUES(gen_random_uuid(),oa,ta,sb,'active'); RAISE EXCEPTION 'DBT-02 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-02 scope target rejected'; END;
 BEGIN INSERT INTO assessment_runs(id,organization_id,assessment_id,target_id,status,source_tool) VALUES(gen_random_uuid(),oa,aa,tb,'queued','fixture'); RAISE EXCEPTION 'DBT-03 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-03 run target rejected'; END;
 BEGIN INSERT INTO assessment_results(id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES(gen_random_uuid(),oa,ra,tb,'x','x','v1'); RAISE EXCEPTION 'DBT-04 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-04 result target rejected'; END;
 BEGIN INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES(gen_random_uuid(),oa,fa,ta,xb,'key',now()); RAISE EXCEPTION 'DBT-05 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-05 occurrence target rejected'; END;
 BEGIN INSERT INTO ml_predictions(id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at) VALUES(gen_random_uuid(),oa,risk_a,fb,model,gen_random_uuid(),'{}','P1',now()); RAISE EXCEPTION 'DBT-06 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-06 risk finding rejected'; END;
 BEGIN INSERT INTO priority_decisions(id,organization_id,finding_id,prediction_id,decided_by,priority) VALUES(gen_random_uuid(),oa,fb,pred,u,'P1'); RAISE EXCEPTION 'DBT-07 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-07 prediction finding rejected'; END;
 BEGIN INSERT INTO verifications(id,organization_id,finding_id,target_id,task_id,run_id,verified_by,outcome,rationale) VALUES(gen_random_uuid(),oa,fa,ta,task_b,ra,u,'passed','fixture'); RAISE EXCEPTION 'DBT-08 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-08 task finding rejected'; END;
 BEGIN INSERT INTO verifications(id,organization_id,finding_id,target_id,task_id,run_id,verified_by,outcome,rationale) VALUES(gen_random_uuid(),oa,fa,ta,task_a,rb,u,'passed','fixture'); RAISE EXCEPTION 'DBT-09 unexpectedly accepted'; EXCEPTION WHEN foreign_key_violation THEN RAISE NOTICE 'DBT-09 run target rejected'; END;
 INSERT INTO priority_decisions(id,organization_id,finding_id,prediction_id,decided_by,priority,reason) VALUES(gen_random_uuid(),oa,fa,NULL,u,'P2','manual');
 RAISE NOTICE 'DBT-11 manual prediction NULL accepted';
 INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES(gen_random_uuid(),oa,fa,ta,xa,'key',now());
 BEGIN INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES(gen_random_uuid(),oa,fa,ta,xa,'key',now()); RAISE EXCEPTION 'DBT-13 unexpectedly accepted'; EXCEPTION WHEN unique_violation THEN RAISE NOTICE 'DBT-13 duplicate rejected'; END;
END $$;
ROLLBACK;
