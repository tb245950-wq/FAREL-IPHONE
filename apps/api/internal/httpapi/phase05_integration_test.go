package httpapi

import (
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"vulnsight/api/internal/auth"
	"vulnsight/api/internal/mlclient"
	"vulnsight/api/internal/persistence"
)

func TestPhase05RiskAndAuthorization(t *testing.T) {
	adminDSN, runtimeDSN := os.Getenv("TEST_PHASE05_ADMIN_DSN"), os.Getenv("TEST_PHASE05_RUNTIME_DSN")
	if adminDSN == "" || runtimeDSN == "" {
		t.Skip("isolated Phase 05 database required")
	}
	if !strings.Contains(adminDSN, "phase05_test") || !strings.Contains(runtimeDSN, "phase05_test") {
		t.Fatal("refusing non-test database")
	}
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
	orgA := seed("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", "P05A"+suffix)
	orgB := seed("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", "P05B"+suffix)
	hash, e := auth.HashPassword("synthetic-phase05-password")
	if e != nil {
		t.Fatal(e)
	}
	actor := func(org, role string) (string, *http.Cookie) {
		id := seed("INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", suffix+role+org[:5]+"@example.test", hash)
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
	_, other := actor(orgB, "Security Analyst")
	_, administrator := actor(orgA, "Administrator")
	_, developer := actor(orgA, "Developer")
	customUser, custom := actor(orgA, "custom")
	customRole := seed("INSERT INTO roles(id,name,organization_id,description,system_defined,status) VALUES(gen_random_uuid(),$1,$2,'read only',false,'ACTIVE') RETURNING id", "phase05_read_"+suffix, orgA)
	for _, key := range []string{"target.read", "finding.read", "finding.history.read", "prediction.read"} {
		if _, e := admin.Exec("INSERT INTO role_permissions(role_id,permission_id) SELECT $1,id FROM permissions WHERE name=$2", customRole, key); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := admin.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3)", orgA, customUser, customRole); e != nil {
		t.Fatal(e)
	}
	asset := seed("INSERT INTO assets(id,organization_id,name,kind) VALUES(gen_random_uuid(),$1,'Synthetic asset','web') RETURNING id", orgA)
	target := seed("INSERT INTO targets(id,organization_id,asset_id,name,base_url,status) VALUES(gen_random_uuid(),$1,$2,'Synthetic target','https://example.test','authorized') RETURNING id", orgA, asset)
	definition := seed("INSERT INTO vulnerability_definitions(id,organization_id,namespace,identifier,title) VALUES(gen_random_uuid(),$1,'synthetic','P05','Synthetic finding') RETURNING id", orgA)
	finding := seed("INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,'Synthetic finding','{}','v1',$4,'open','high',now(),now()) RETURNING id", orgA, target, definition, suffix)
	gin.SetMode(gin.ReleaseMode)
	router := NewRouter(runtime.PingContext, slog.New(slog.NewTextHandler(io.Discard, nil)))
	NewAuthAPI(runtime, "http://localhost:3001", "", false, 5, 15).Register(router)
	path := func(s string) string { return "/organizations/" + orgA + s }
	req := func(method, url string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, e := json.Marshal(body)
			if e != nil {
				t.Fatal(e)
			}
			reader = strings.NewReader(string(raw))
		} else if method == "POST" {
			reader = strings.NewReader("{}")
		}
		r := httptest.NewRequest(method, url, reader)
		if method != "GET" {
			r.Header.Set("Origin", "http://localhost:3001")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	status := func(method, url string, body any, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := req(method, url, body, cookie)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d %s", method, url, w.Code, want, w.Body.String())
		}
		return w
	}
	dataID := func(w *httptest.ResponseRecorder) string {
		t.Helper()
		var x struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if json.Unmarshal(w.Body.Bytes(), &x) != nil || !uuidPattern.MatchString(x.Data.ID) {
			t.Fatalf("id missing: %s", w.Body.String())
		}
		return x.Data.ID
	}
	base := path("/findings/" + finding)
	initial := status("POST", base+"/risk-assessments", nil, analyst, 201)
	if !strings.Contains(initial.Body.String(), "INSUFFICIENT_DATA") || !strings.Contains(initial.Body.String(), `"risk_score":null`) {
		t.Fatal("unknown factors did not abstain")
	}
	context := map[string]any{"criticality": 5, "exposure": "INTERNET", "justification": "owner impact review", "source": "synthetic asset owner"}
	status("PATCH", path("/assets/"+asset+"/context"), context, analyst, 200)
	if body := status("GET", path("/assets/"+asset+"/context/history"), nil, analyst, 200).Body.String(); !strings.Contains(body, `"previous_exposure":"UNKNOWN"`) {
		t.Fatal("asset history lost original context")
	}
	for n := 1; n <= 5; n++ {
		context["criticality"] = n
		context["exposure"] = []string{"INTERNET", "INTERNAL", "ISOLATED", "UNKNOWN", "INTERNET"}[n-1]
		status("PATCH", path("/assets/"+asset+"/context"), context, analyst, 200)
	}
	context["criticality"] = 5
	context["exposure"] = "INTERNET"
	for _, cookie := range []*http.Cookie{administrator, developer, custom} {
		status("PATCH", path("/assets/"+asset+"/context"), context, cookie, 403)
	}
	status("PATCH", path("/assets/"+asset+"/context"), map[string]any{"criticality": 6, "exposure": "INTERNET", "justification": "bad", "source": "test"}, analyst, 400)
	status("PATCH", path("/assets/"+asset+"/context"), map[string]any{"criticality": 5, "exposure": "PUBLIC", "justification": "bad", "source": "test"}, analyst, 400)
	status("GET", "/organizations/"+orgB+"/assets/"+asset+"/context", nil, other, 404)
	now := time.Now().UTC().Add(-time.Minute)
	evidence := func(kind, state, source, version, vector string, score any, verified time.Time) map[string]any {
		return map[string]any{"kind": kind, "state": state, "source": source, "reference": "synthetic-review-reference", "observedAt": verified.Add(-time.Hour), "verifiedAt": verified, "cvssVersion": version, "cvssVector": vector, "cvssScore": score}
	}
	status("POST", base+"/context-evidence", evidence("CVSS", "", "VENDOR_ADVISORY", "3.1", "", 8.5, now), analyst, 201)
	status("POST", base+"/context-evidence", evidence("EXPLOITABILITY", "CONFIRMED", "CISA_KEV", "", "", nil, now), analyst, 201)
	status("POST", base+"/context-evidence", evidence("THREAT", "ACTIVE", "THREAT_REPORT", "", "", nil, now), analyst, 201)
	status("POST", base+"/context-evidence", evidence("CVSS", "", "VENDOR_ADVISORY", "3.1", "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H", 5.0, now), analyst, 400)
	status("POST", base+"/context-evidence", evidence("CVSS", "", "VENDOR_ADVISORY", "", "", 8.5, now), analyst, 400)
	status("POST", base+"/context-evidence", evidence("THREAT", "NOT_OBSERVED", "CISA_KEV", "", "", nil, now), analyst, 400)
	status("POST", base+"/context-evidence", evidence("THREAT", "ACTIVE", "THREAT_REPORT", "", "", nil, now), custom, 403)
	complete := status("POST", base+"/risk-assessments", nil, analyst, 201)
	if !strings.Contains(complete.Body.String(), `"risk_score":9.4`) || !strings.Contains(complete.Body.String(), `"risk_class":"CRITICAL"`) {
		t.Fatalf("fixture A mismatch: %s", complete.Body.String())
	}
	riskID := dataID(complete)
	status("GET", base+"/risk-assessments/"+riskID+"/factors", nil, analyst, 200)
	status("GET", base+"/risk-assessments/current", nil, analyst, 200)
	var factorCount int
	var contributionSum float64
	if e := admin.QueryRow("SELECT count(*),sum(contribution) FROM risk_factor_values WHERE organization_id=$1 AND risk_assessment_id=$2", orgA, riskID).Scan(&factorCount, &contributionSum); e != nil || factorCount != 5 || contributionSum != 9.4 {
		t.Fatal("risk factor snapshot incomplete", factorCount, contributionSum, e)
	}
	var snapshot []byte
	if e := admin.QueryRow("SELECT input_snapshot FROM risk_assessments WHERE id=$1", riskID).Scan(&snapshot); e != nil || !strings.Contains(string(snapshot), "synthetic-review-reference") {
		t.Fatal("risk provenance missing")
	}
	modelVersion := "MOCK-P05-" + suffix
	model := seed("INSERT INTO ml_models(id,model_name,model_version,feature_schema_version,artifact_digest) VALUES(gen_random_uuid(),'test-only-mock',$1,'test-only','test-only-no-artifact') RETURNING id", modelVersion)
	saveFixture := func(modelID, version, provenance string) string {
		t.Helper()
		requestID := seed("SELECT gen_random_uuid()")
		request := mlclient.Request{ContractVersion: "v1", RequestID: requestID, FeatureSchemaVersion: "test-only", RequestedModelVersion: version, Features: json.RawMessage(`{"test_only":true}`)}
		response := mlclient.Response{ContractVersion: "v1", RequestID: requestID, FeatureSchemaVersion: "test-only", ModelVersion: version, PredictedPriority: "P1", PredictedAt: time.Now().UTC()}
		id, e := persistence.SavePrediction(t.Context(), runtime, orgA, finding, riskID, modelID, analystID, request, response, provenance)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	mockPrediction := saveFixture(model, modelVersion, "MOCK")
	status("POST", base+"/priority-decisions/accept", map[string]string{"predictionID": mockPrediction}, analyst, 404)
	if body := status("GET", base+"/predictions", nil, analyst, 200).Body.String(); !strings.Contains(body, `"data":[]`) {
		t.Fatal("mock prediction exposed as real", body)
	}
	// Synthetic REAL-provenance row exercises decision paths only in this disposable test database.
	realVersion := "SYNTHETIC-REAL-PATH-" + suffix
	realModel := seed("INSERT INTO ml_models(id,model_name,model_version,feature_schema_version,artifact_digest) VALUES(gen_random_uuid(),'synthetic-test-path',$1,'test-only','test-only-no-artifact') RETURNING id", realVersion)
	realPrediction := saveFixture(realModel, realVersion, "REAL")
	status("POST", base+"/priority-decisions/accept", map[string]string{"predictionID": realPrediction}, analyst, 201)
	status("POST", base+"/priority-decisions/override", map[string]string{"predictionID": realPrediction, "priority": "P2", "justification": "analyst judgment"}, analyst, 201)
	status("POST", base+"/priority-decisions/override", map[string]string{"predictionID": realPrediction, "priority": "P1", "justification": "same"}, analyst, 400)
	var retained string
	if e := admin.QueryRow("SELECT predicted_priority FROM ml_predictions WHERE id=$1", realPrediction).Scan(&retained); e != nil || retained != "P1" {
		t.Fatal("prediction overwritten")
	}
	status("POST", base+"/analyst-severity", map[string]string{"severity": "LOW", "justification": "separate analyst assessment"}, analyst, 201)
	var original string
	if e := admin.QueryRow("SELECT severity FROM findings WHERE id=$1", finding).Scan(&original); e != nil || original != "high" {
		t.Fatal("scanner severity changed")
	}
	manual := status("POST", base+"/priority-decisions/manual", map[string]string{"priority": "P2", "justification": "manual review while ML unavailable"}, analyst, 201)
	if !strings.Contains(manual.Body.String(), `"provenance":"MANUAL"`) {
		t.Fatal("manual provenance missing")
	}
	status("POST", base+"/priority-decisions/manual", map[string]string{"priority": "P1"}, analyst, 400)
	status("POST", base+"/priority-decisions/manual", map[string]string{"priority": "P1", "justification": "no"}, developer, 403)
	status("POST", base+"/priority-decisions/manual", map[string]string{"priority": "P1", "justification": "no"}, custom, 403)
	status("POST", base+"/predictions/request", nil, analyst, 503)
	status("GET", base+"/predictions", nil, analyst, 200)
	status("GET", base+"/priority-decisions", nil, analyst, 200)
	status("GET", "/organizations/"+orgB+"/findings/"+finding+"/priority-decisions", nil, other, 404)
	status("GET", base+"/risk-assessments/current", nil, developer, 404)
	if _, e := admin.Exec("INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) SELECT gen_random_uuid(),$1,$2,user_id,'open' FROM organization_members WHERE organization_id=$1 AND user_id=(SELECT s.user_id FROM sessions s WHERE s.token_hash=$3)", orgA, finding, digest(developer.Value)); e != nil {
		t.Fatal(e)
	}
	status("GET", base+"/risk-assessments/current", nil, developer, 200)
	status("POST", base+"/risk-assessments", nil, developer, 403)
	context["exposure"] = "INTERNAL"
	status("PATCH", path("/assets/"+asset+"/context"), context, analyst, 200)
	outdated := status("GET", base+"/risk-assessments/current", nil, analyst, 200)
	if !strings.Contains(outdated.Body.String(), `"outdated":true`) {
		t.Fatal("changed context did not mark risk stale")
	}
	staleFinding := seed("INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,severity,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,'Stale evidence','{\"url\":\"stale\"}','v1',$4,'open','high',now(),now()) RETURNING id", orgA, target, definition, suffix+"stale")
	staleBase := path("/findings/" + staleFinding)
	status("POST", staleBase+"/context-evidence", evidence("CVSS", "", "VENDOR_ADVISORY", "3.1", "", 8.5, now), analyst, 201)
	status("POST", staleBase+"/context-evidence", evidence("EXPLOITABILITY", "CONFIRMED", "CISA_KEV", "", "", nil, time.Now().UTC().Add(-31*24*time.Hour)), analyst, 201)
	status("POST", staleBase+"/context-evidence", evidence("THREAT", "ACTIVE", "THREAT_REPORT", "", "", nil, time.Now().UTC().Add(-8*24*time.Hour)), analyst, 201)
	abstain := status("POST", staleBase+"/risk-assessments", nil, analyst, 201)
	if !strings.Contains(abstain.Body.String(), "EXPLOITABILITY_EXPIRED") || !strings.Contains(abstain.Body.String(), "THREAT_EXPIRED") {
		t.Fatal("expired evidence not rejected")
	}
	status("GET", base+"/risk-assessments", nil, analyst, 200)
	var historical float64
	if e := admin.QueryRow("SELECT risk_score FROM risk_assessments WHERE id=$1", riskID).Scan(&historical); e != nil || historical != 9.4 {
		t.Fatal("historical risk changed")
	}
	if _, e := runtime.Exec("UPDATE risk_assessments SET risk_score=0 WHERE id=$1", riskID); e == nil {
		t.Fatal("runtime altered historical risk")
	}
	var audits int
	if e := admin.QueryRow("SELECT count(*) FROM audit_logs WHERE organization_id=$1 AND action IN ('risk.assess','priority.manual','asset.context.update')", orgA).Scan(&audits); e != nil || audits < 4 {
		t.Fatal("security audit missing", audits, e)
	}
	if _, e := runtime.Exec("CREATE TABLE phase05_forbidden(id int)"); e == nil {
		t.Fatal("runtime DDL allowed")
	}
}
