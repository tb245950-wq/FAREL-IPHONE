package httpapi

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"vulnsight/api/internal/auth"
)

func TestPhase06OfflineWorkflow(t *testing.T) {
	adminDSN, runtimeDSN := os.Getenv("TEST_PHASE06_ADMIN_DSN"), os.Getenv("TEST_PHASE06_RUNTIME_DSN")
	if adminDSN == "" || runtimeDSN == "" {
		t.Skip("isolated Phase 06 PostgreSQL required")
	}
	if !strings.Contains(adminDSN, "phase06_test") || !strings.Contains(runtimeDSN, "phase06_test") {
		t.Fatal("refusing non-test database")
	}
	evidenceDir := t.TempDir()
	t.Setenv("EVIDENCE_DIR", evidenceDir)
	admin, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	runtime, e := sql.Open("pgx", runtimeDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer runtime.Close()
	if e = runtime.Ping(); e != nil {
		t.Fatal(e)
	}
	suffix, e := randomToken()
	if e != nil {
		t.Fatal(e)
	}
	suffix = strings.ToLower(suffix[:10])
	seed := func(q string, args ...any) string {
		t.Helper()
		var id string
		if e := admin.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	orgA := seed("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", "P06A"+suffix)
	orgB := seed("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", "P06B"+suffix)
	hash, e := auth.HashPassword("synthetic-phase06-password")
	if e != nil {
		t.Fatal(e)
	}
	actorCount := 0
	actor := func(org, role string) (string, *http.Cookie) {
		actorCount++
		id := seed("INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", fmt.Sprintf("%s%s%s%d@example.test", suffix, role, org[:5], actorCount), hash)
		if _, e := admin.Exec("INSERT INTO organization_members(organization_id,user_id) VALUES($1,$2)", org, id); e != nil {
			t.Fatal(e)
		}
		if role != "custom" {
			if _, e := admin.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) SELECT $1,$2,id FROM roles WHERE name=$3 AND system_defined", org, id, role); e != nil {
				t.Fatal(e)
			}
		}
		token, e := randomToken()
		if e != nil {
			t.Fatal(e)
		}
		if _, e := admin.Exec("INSERT INTO sessions(id,user_id,token_hash,expires_at) VALUES(gen_random_uuid(),$1,$2,now()+interval '8 hours')", id, digest(token)); e != nil {
			t.Fatal(e)
		}
		return id, &http.Cookie{Name: sessionCookie, Value: token}
	}
	analystID, analyst := actor(orgA, "Security Analyst")
	devID, developer := actor(orgA, "Developer")
	dev2ID, developer2 := actor(orgA, "Developer")
	_, other := actor(orgB, "Security Analyst")
	foreignDevID, _ := actor(orgB, "Developer")
	adminID, administrator := actor(orgA, "Administrator")
	customID, custom := actor(orgA, "custom")
	customRole := seed("INSERT INTO roles(id,name,organization_id,description,system_defined,status) VALUES(gen_random_uuid(),$1,$2,'read only',false,'ACTIVE') RETURNING id", "phase06_read_"+suffix, orgA)
	if _, e = admin.Exec("INSERT INTO role_permissions(role_id,permission_id) SELECT $1,id FROM permissions WHERE name='remediation.read'", customRole); e != nil {
		t.Fatal(e)
	}
	if _, e = admin.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3)", orgA, customID, customRole); e != nil {
		t.Fatal(e)
	}
	asset := seed("INSERT INTO assets(id,organization_id,name,kind) VALUES(gen_random_uuid(),$1,'Synthetic','web') RETURNING id", orgA)
	target := seed("INSERT INTO targets(id,organization_id,asset_id,name,base_url,status) VALUES(gen_random_uuid(),$1,$2,'Synthetic','https://example.test','authorized') RETURNING id", orgA, asset)
	scope := seed("INSERT INTO target_scopes(id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until,authorizing_party,created_by,approved_by,approved_at,status) VALUES(gen_random_uuid(),$1,$2,'https://example.test/','synthetic authorization',now()-interval '1 day',now()+interval '1 day','synthetic owner',$3,$4,now(),'APPROVED') RETURNING id", orgA, target, analystID, adminID)
	def := seed("INSERT INTO vulnerability_definitions(id,organization_id,namespace,identifier,title) VALUES(gen_random_uuid(),$1,'nuclei','X-TEST','Synthetic') RETURNING id", orgA)
	affected := `{"method":"GET","location":"","url":"https://example.test/v"}`
	finding := seed("INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,'Synthetic',$4,'v1',$5,'open','high',now()-interval '2 hours',now()-interval '2 hours') RETURNING id", orgA, target, def, affected, suffix)
	gin.SetMode(gin.ReleaseMode)
	router := NewRouter(runtime.PingContext, slog.New(slog.NewTextHandler(io.Discard, nil)))
	api := NewAuthAPI(runtime, "http://localhost:3001", "", false, 5, 15)
	api.Register(router)
	path := func(s string) string { return "/organizations/" + orgA + s }
	req := func(method, url string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var r io.Reader
		if body != nil {
			raw, e := json.Marshal(body)
			if e != nil {
				t.Fatal(e)
			}
			r = bytes.NewReader(raw)
		}
		request := httptest.NewRequest(method, url, r)
		if method != "GET" {
			request.Header.Set("Origin", "http://localhost:3001")
		}
		if body != nil {
			request.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			request.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, request)
		return w
	}
	want := func(method, url string, body any, cookie *http.Cookie, code int) *httptest.ResponseRecorder {
		t.Helper()
		w := req(method, url, body, cookie)
		if w.Code != code {
			t.Fatalf("%s %s got %d want %d %s", method, url, w.Code, code, w.Body.String())
		}
		return w
	}
	idOf := func(w *httptest.ResponseRecorder) string {
		t.Helper()
		var result struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if json.Unmarshal(w.Body.Bytes(), &result) != nil || !uuidPattern.MatchString(result.Data.ID) {
			t.Fatalf("missing ID %s", w.Body.String())
		}
		return result.Data.ID
	}
	base := path("/findings/" + finding)
	noTaskDef := seed("INSERT INTO vulnerability_definitions(id,organization_id,namespace,identifier,title) VALUES(gen_random_uuid(),$1,'synthetic','NO-TASK','No task') RETURNING id", orgA)
	noTaskFinding := seed("INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,'No task',$4,'v1',$5,'open','low',now()-interval '2 hours',now()-interval '2 hours') RETURNING id", orgA, target, noTaskDef, affected, suffix+"notask")
	want("POST", path("/findings/"+noTaskFinding+"/close"), map[string]any{"version": 1, "justification": "no remediation"}, analyst, 409)
	if p := want("GET", path("/permissions"), nil, custom, 200); strings.Contains(p.Body.String(), "remediation.evidence.read") {
		t.Fatal("custom role received private evidence permission")
	}
	want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": devID, "reason": "assign"}, analyst, 409)
	want("POST", base+"/priority-decisions/manual", map[string]any{"priority": "P2", "justification": "synthetic manual decision"}, analyst, 201)
	want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": devID, "reason": "cross tenant"}, other, 404)
	want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": analystID, "reason": "invalid assignee"}, analyst, 409)
	want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": foreignDevID, "reason": "foreign assignee"}, analyst, 409)
	task := idOf(want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": devID, "reason": "fix"}, analyst, 201))
	taskPath := path("/remediation-tasks/" + task)
	task2 := idOf(want("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": dev2ID, "reason": "second required fix"}, analyst, 201))
	task2Path := path("/remediation-tasks/" + task2)
	want("GET", task2Path, nil, developer2, 200)
	want("POST", task2Path+"/reassign", map[string]any{"assigneeID": devID, "reason": "handoff to owner of shared fix", "version": 1}, analyst, 200)
	want("GET", task2Path, nil, developer2, 404)
	if history := want("GET", task2Path+"/history", nil, developer, 200); !strings.Contains(history.Body.String(), dev2ID) || !strings.Contains(history.Body.String(), devID) || !strings.Contains(history.Body.String(), "handoff to owner") {
		t.Fatal("reassignment history incomplete")
	}
	want("POST", task2Path+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 2, "reason": "start"}, developer, 200)
	want("POST", task2Path+"/progress", map[string]any{"state": "SUBMITTED", "version": 3, "reason": "ready"}, developer, 200)
	want("GET", taskPath, nil, developer, 200)
	want("GET", taskPath, nil, other, 404)
	want("POST", taskPath+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 1, "reason": "start"}, administrator, 403)
	want("POST", taskPath+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 1, "reason": "custom escalation"}, custom, 403)
	want("POST", taskPath+"/progress", map[string]any{"state": "VERIFIED", "version": 1, "reason": "skip"}, developer, 409)
	want("POST", taskPath+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 1, "reason": "start"}, developer, 200)
	want("POST", taskPath+"/notes", map[string]any{"note": "implemented change"}, developer, 201)
	if notes := want("GET", taskPath+"/notes", nil, developer, 200); !strings.Contains(notes.Body.String(), "implemented change") {
		t.Fatal("remediation note missing")
	}
	want("POST", taskPath+"/progress", map[string]any{"state": "SUBMITTED", "version": 2, "reason": "ready"}, developer, 200)
	want("POST", taskPath+"/reassign", map[string]any{"assigneeID": analystID, "reason": "bypass", "version": 3}, analyst, 409)
	want("POST", base+"/close", map[string]any{"version": 1, "justification": "too early"}, analyst, 409)
	upload := func(name, mime string, content []byte, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="file"; filename="`+name+`"`)
		h.Set("Content-Type", mime)
		p, e := m.CreatePart(h)
		if e != nil {
			t.Fatal(e)
		}
		p.Write(content)
		m.Close()
		r := httptest.NewRequest("POST", taskPath+"/evidence", &b)
		r.Header.Set("Origin", "http://localhost:3001")
		r.Header.Set("Content-Type", m.FormDataContentType())
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	if w := upload("proof.txt", "text/plain", []byte("synthetic proof"), developer); w.Code != 201 {
		t.Fatalf("upload %d %s", w.Code, w.Body.String())
	} else {
		evidenceID := idOf(w)
		want("GET", taskPath+"/evidence/"+evidenceID+"/download", nil, administrator, 403)
		want("GET", taskPath+"/evidence/"+evidenceID+"/download", nil, custom, 403)
		dl := want("GET", taskPath+"/evidence/"+evidenceID+"/download", nil, developer, 200)
		if dl.Body.String() != "synthetic proof" || !strings.HasPrefix(dl.Header().Get("Content-Disposition"), "attachment;") {
			t.Fatal("private evidence response")
		}
		var uploaded struct {
			Data struct {
				SHA256 string `json:"sha256"`
			} `json:"data"`
		}
		if json.Unmarshal(w.Body.Bytes(), &uploaded) != nil {
			t.Fatal("upload digest absent")
		}
		actual := sha256.Sum256(dl.Body.Bytes())
		if uploaded.Data.SHA256 != hex.EncodeToString(actual[:]) {
			t.Fatal("evidence integrity digest mismatch")
		}
		var storageID string
		if e := admin.QueryRow("SELECT storage_id FROM remediation_evidence WHERE organization_id=$1 AND id=$2", orgA, evidenceID).Scan(&storageID); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(evidenceDir, storageID), []byte("tampered bytes"), 0600); e != nil {
			t.Fatal(e)
		}
		want("GET", taskPath+"/evidence/"+evidenceID+"/download", nil, developer, 503)
		if e := os.WriteFile(filepath.Join(evidenceDir, storageID), []byte("synthetic proof"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if w := upload("bad.html", "text/html", []byte("<script>x</script>"), developer); w.Code != 400 {
		t.Fatal("HTML accepted")
	}
	var updateID string
	if e := admin.QueryRow("SELECT id FROM remediation_updates WHERE organization_id=$1 AND task_id=$2 AND note='Evidence uploaded' ORDER BY created_at DESC LIMIT 1", orgA, task).Scan(&updateID); e != nil {
		t.Fatal(e)
	}
	if _, e := admin.Exec("INSERT INTO remediation_evidence(id,organization_id,update_id,artifact_ref,content_digest,task_id) VALUES(gen_random_uuid(),$1,$2,'forged','digest',$3)", orgA, updateID, task2); e == nil {
		t.Fatal("database accepted evidence bound to wrong task")
	}
	if w := upload("huge.txt", "text/plain", bytes.Repeat([]byte("x"), maxEvidenceSize+1), developer); w.Code != 413 {
		t.Fatalf("oversized evidence got %d", w.Code)
	}
	filesBefore, e := os.ReadDir(evidenceDir)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := admin.Exec("REVOKE INSERT ON remediation_evidence FROM vulnsight_app"); e != nil {
		t.Fatal(e)
	}
	if w := upload("failed.txt", "text/plain", []byte("must roll back"), developer); w.Code != 503 {
		t.Fatalf("database failure upload got %d", w.Code)
	}
	if _, e := admin.Exec("GRANT INSERT ON remediation_evidence TO vulnsight_app"); e != nil {
		t.Fatal(e)
	}
	filesAfter, e := os.ReadDir(evidenceDir)
	if e != nil || len(filesAfter) != len(filesBefore) {
		t.Fatal("failed upload left orphan file")
	}
	want("POST", taskPath+"/verification/start", map[string]any{"version": 3, "reason": "review"}, developer, 403)
	want("POST", taskPath+"/verification/start", map[string]any{"version": 3, "reason": "review"}, analyst, 200)
	want("POST", task2Path+"/verification/start", map[string]any{"version": 4, "reason": "review second task"}, analyst, 200)
	want("POST", taskPath+"/verification", map[string]any{"runID": "00000000-0000-4000-8000-000000000000", "outcome": "PASSED", "justification": "no coverage", "version": 4}, analyst, 409)
	proof := sha256.Sum256([]byte("synthetic negative test"))
	digestProof := hex.EncodeToString(proof[:])
	coverage := func(taskID, state string) map[string]any {
		return map[string]any{"taskID": taskID, "endpoint": "https://example.test/v", "method": "GET", "vulnerabilityContext": "X-TEST", "procedure": "authorized manual retest of exact vulnerable method and endpoint", "observedState": state, "evidenceRef": "synthetic private test record", "evidenceDigest": digestProof, "limitations": "none"}
	}
	reassess := func(covers []map[string]any) *httptest.ResponseRecorder {
		now := time.Now().UTC()
		return req("POST", path("/reassessments"), map[string]any{"targetID": target, "findingID": finding, "scopeID": scope, "sourceTool": "MANUAL", "startedAt": now, "finishedAt": now, "artifactRef": "synthetic private retest record", "coverage": covers}, analyst)
	}
	old := time.Now().Add(-time.Hour).UTC()
	want("POST", path("/reassessments"), map[string]any{"targetID": target, "findingID": finding, "scopeID": scope, "sourceTool": "MANUAL", "startedAt": old, "finishedAt": old, "artifactRef": "old retest", "coverage": []map[string]any{coverage(task, "REMEDIATED")}}, analyst, 409)
	want("POST", path("/reassessments"), map[string]any{"targetID": target, "findingID": noTaskFinding, "scopeID": scope, "sourceTool": "MANUAL", "startedAt": time.Now().UTC(), "finishedAt": time.Now().UTC(), "artifactRef": "unrelated", "coverage": []map[string]any{coverage(task, "REMEDIATED")}}, analyst, 409)
	if w := reassess([]map[string]any{coverage(task, "REMEDIATED"), coverage(task2, "INCONCLUSIVE")}); w.Code != 201 {
		t.Fatalf("reassess %d %s", w.Code, w.Body.String())
	} else {
		run := idOf(w)
		want("POST", taskPath+"/verification", map[string]any{"runID": run, "outcome": "PASSED", "justification": "test passed", "version": 4}, developer, 403)
		want("POST", taskPath+"/verification", map[string]any{"runID": run, "outcome": "INSUFFICIENT_EVIDENCE", "justification": "inconsistent", "version": 4}, analyst, 409)
		want("POST", taskPath+"/verification", map[string]any{"runID": run, "outcome": "PASSED", "justification": "condition no longer reproducible", "version": 4}, analyst, 201)
		want("POST", base+"/close", map[string]any{"version": 1, "justification": "second task pending"}, analyst, 409)
		want("POST", task2Path+"/verification", map[string]any{"runID": run, "outcome": "INSUFFICIENT_EVIDENCE", "justification": "coverage lacks conclusive result", "version": 5}, analyst, 201)
		want("POST", base+"/close", map[string]any{"version": 1, "justification": "insufficient"}, analyst, 409)
	}
	scanAt := time.Now().UTC()
	reportBytes, e := json.Marshal(map[string]any{"template-id": "X-TEST", "info": map[string]any{"name": "Synthetic", "severity": "high"}, "matched-at": "https://example.test/v", "method": "GET", "timestamp": scanAt.Format(time.RFC3339Nano)})
	if e != nil {
		t.Fatal(e)
	}
	if _, e := admin.Exec("UPDATE vulnerability_definitions SET namespace='zap' WHERE id=$1", def); e != nil {
		t.Fatal(e)
	}
	want("POST", path("/reassessments"), map[string]any{"targetID": target, "findingID": finding, "scopeID": scope, "sourceTool": "nuclei", "reportFormat": "nuclei-jsonl", "report": string(reportBytes), "startedAt": scanAt, "finishedAt": scanAt, "artifactRef": "mismatched scanner", "coverage": []map[string]any{coverage(task2, "PERSISTENT")}}, analyst, 409)
	if _, e := admin.Exec("UPDATE vulnerability_definitions SET namespace='nuclei' WHERE id=$1", def); e != nil {
		t.Fatal(e)
	}
	failedRun := idOf(want("POST", path("/reassessments"), map[string]any{"targetID": target, "findingID": finding, "scopeID": scope, "sourceTool": "nuclei", "reportFormat": "nuclei-jsonl", "report": string(reportBytes), "startedAt": scanAt, "finishedAt": scanAt, "artifactRef": "synthetic nuclei report", "coverage": []map[string]any{coverage(task2, "PERSISTENT")}}, analyst, 201))
	var imported int
	if e := admin.QueryRow("SELECT count(*) FROM finding_occurrences WHERE organization_id=$1 AND finding_id=$2", orgA, finding).Scan(&imported); e != nil || imported != 1 {
		t.Fatal("reassessment finding occurrence not preserved")
	}
	want("POST", task2Path+"/verification", map[string]any{"runID": failedRun, "outcome": "FAILED", "justification": "condition persists", "version": 5}, analyst, 201)
	want("POST", task2Path+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 6, "reason": "rework"}, developer, 200)
	want("POST", task2Path+"/progress", map[string]any{"state": "SUBMITTED", "version": 7, "reason": "second submission"}, developer, 200)
	want("POST", task2Path+"/verification/start", map[string]any{"version": 8, "reason": "review rework"}, analyst, 200)
	if _, e := admin.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) SELECT $1,$2,id FROM roles WHERE name='Security Analyst' AND system_defined", orgA, devID); e != nil {
		t.Fatal(e)
	}
	want("POST", task2Path+"/verification", map[string]any{"runID": failedRun, "outcome": "FAILED", "justification": "self verify", "version": 9}, developer, 409)
	want("POST", task2Path+"/verification", map[string]any{"runID": failedRun, "outcome": "PASSED", "justification": "stale", "version": 9}, analyst, 409)
	passedRun := idOf(reassess([]map[string]any{coverage(task2, "REMEDIATED")}))
	want("POST", task2Path+"/verification", map[string]any{"runID": passedRun, "outcome": "PASSED", "justification": "rework passed", "version": 9}, analyst, 201)
	want("GET", taskPath+"/history", nil, developer, 200)
	want("GET", taskPath+"/verifications", nil, developer, 200)
	var findingVersion int
	if e := admin.QueryRow("SELECT version FROM findings WHERE id=$1", finding).Scan(&findingVersion); e != nil {
		t.Fatal(e)
	}
	var closeRace, createRace *httptest.ResponseRecorder
	var race sync.WaitGroup
	race.Add(2)
	go func() {
		defer race.Done()
		closeRace = req("POST", base+"/close", map[string]any{"version": findingVersion, "justification": "all verified"}, analyst)
	}()
	go func() {
		defer race.Done()
		createRace = req("POST", path("/remediation-tasks"), map[string]any{"findingID": finding, "assigneeID": devID, "reason": "concurrent required work"}, analyst)
	}()
	race.Wait()
	if closeRace.Code == 409 && createRace.Code == 201 {
		third := idOf(createRace)
		thirdPath := path("/remediation-tasks/" + third)
		want("POST", thirdPath+"/progress", map[string]any{"state": "IN_PROGRESS", "version": 1, "reason": "fix"}, developer, 200)
		want("POST", thirdPath+"/progress", map[string]any{"state": "SUBMITTED", "version": 2, "reason": "ready"}, developer, 200)
		want("POST", thirdPath+"/verification/start", map[string]any{"version": 3, "reason": "review"}, analyst, 200)
		thirdRun := idOf(reassess([]map[string]any{coverage(third, "REMEDIATED")}))
		want("POST", thirdPath+"/verification", map[string]any{"runID": thirdRun, "outcome": "PASSED", "justification": "third task passed", "version": 4}, analyst, 201)
		want("POST", base+"/close", map[string]any{"version": findingVersion, "justification": "all required tasks now verified"}, analyst, 200)
	} else if closeRace.Code != 200 || createRace.Code != 409 {
		t.Fatalf("concurrent closure/assignment violated invariant: close=%d create=%d", closeRace.Code, createRace.Code)
	}
	var status string
	if e := admin.QueryRow("SELECT status,version FROM findings WHERE id=$1", finding).Scan(&status, &findingVersion); e != nil || status != "closed" {
		t.Fatal("finding not closed")
	}
	recurrenceAssessment := seed("INSERT INTO assessments(id,organization_id,target_id,scope_id,status) VALUES(gen_random_uuid(),$1,$2,$3,'completed') RETURNING id", orgA, target, scope)
	recurrenceRun := seed("INSERT INTO assessment_runs(id,organization_id,assessment_id,target_id,run_kind,status,source_tool,started_at,finished_at) VALUES(gen_random_uuid(),$1,$2,$3,'reassessment','succeeded','synthetic',now(),now()) RETURNING id", orgA, recurrenceAssessment, target)
	recurrenceResult := seed("INSERT INTO assessment_results(id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES(gen_random_uuid(),$1,$2,$3,'synthetic recurrence',$4,'test') RETURNING id", orgA, recurrenceRun, target, suffix+"recurrence")
	if _, e := admin.Exec("INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,now())", orgA, finding, target, recurrenceResult, suffix+"record"); e != nil {
		t.Fatal(e)
	}
	want("POST", base+"/reopen", map[string]any{"version": findingVersion, "justification": "confirmed same-identity recurrence"}, analyst, 200)
	want("POST", base+"/close", map[string]any{"version": findingVersion + 1, "justification": "stale prior pass"}, analyst, 409)
	var verificationCount int
	if e := admin.QueryRow("SELECT count(*) FROM verifications WHERE organization_id=$1 AND finding_id=$2", orgA, finding).Scan(&verificationCount); e != nil || verificationCount < 4 {
		t.Fatalf("verification history lost: %d", verificationCount)
	}
	var evidenceCount int
	if e := admin.QueryRow("SELECT count(*) FROM remediation_evidence WHERE organization_id=$1 AND task_id=$2", orgA, task).Scan(&evidenceCount); e != nil {
		t.Fatal(e)
	}
	api.evidenceDir = filepath.Join(evidenceDir, "missing")
	if w := upload("later.txt", "text/plain", []byte("must fail"), developer); w.Code != 503 {
		t.Fatalf("storage failure got %d", w.Code)
	}
	var afterFailure int
	if e := admin.QueryRow("SELECT count(*) FROM remediation_evidence WHERE organization_id=$1 AND task_id=$2", orgA, task).Scan(&afterFailure); e != nil || afterFailure != evidenceCount {
		t.Fatal("failed upload left metadata")
	}
	var audits int
	if e := admin.QueryRow("SELECT count(*) FROM audit_logs WHERE organization_id=$1 AND action LIKE 'remediation.%'", orgA).Scan(&audits); e != nil || audits < 3 {
		t.Fatal("remediation audit missing")
	}
	if _, e := runtime.Exec("CREATE TABLE phase06_forbidden(id int)"); e == nil {
		t.Fatal("runtime DDL permitted")
	}
}
