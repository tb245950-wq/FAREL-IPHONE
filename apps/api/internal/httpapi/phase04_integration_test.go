package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"io"
	"log/slog"
	"vulnsight/api/internal/auth"
)

func TestPhase04Operations(t *testing.T) {
	adminDSN, runtimeDSN := os.Getenv("TEST_PHASE04_ADMIN_DSN"), os.Getenv("TEST_PHASE04_RUNTIME_DSN")
	if adminDSN == "" || runtimeDSN == "" {
		t.Skip("isolated Phase 04 PostgreSQL 17 DSNs required")
	}
	if !strings.Contains(adminDSN, "phase04_test") || !strings.Contains(runtimeDSN, "phase04_test") {
		t.Fatal("refusing non-test database")
	}
	adminDB, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer adminDB.Close()
	runtimeDB, e := sql.Open("pgx", runtimeDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer runtimeDB.Close()
	if e = runtimeDB.Ping(); e != nil {
		t.Fatal(e)
	}
	suffix, e := randomToken()
	if e != nil {
		t.Fatal(e)
	}
	suffix = strings.ToLower(suffix[:10])
	mkOrg := func() string {
		var id string
		if e := adminDB.QueryRow("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", "Phase04 "+suffix).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	orgA, orgB := mkOrg(), mkOrg()
	hash, e := auth.HashPassword("synthetic-phase04-password")
	if e != nil {
		t.Fatal(e)
	}
	mkUser := func(org, role string) (string, string) {
		var id string
		email := strings.ToLower(strings.ReplaceAll(role, " ", "")) + suffix + org[:5] + "@example.test"
		if e := adminDB.QueryRow("INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", email, hash).Scan(&id); e != nil {
			t.Fatal(e)
		}
		if _, e := adminDB.Exec("INSERT INTO organization_members(organization_id,user_id) VALUES($1,$2)", org, id); e != nil {
			t.Fatal(e)
		}
		if role != "custom" {
			if _, e := adminDB.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) SELECT $1,$2,id FROM roles WHERE name=$3 AND system_defined", org, id, role); e != nil {
				t.Fatal(e)
			}
		}
		return id, email
	}
	adminA, adminEmail := mkUser(orgA, "Administrator")
	_, analystEmail := mkUser(orgA, "Security Analyst")
	developer, developerEmail := mkUser(orgA, "Developer")
	_, adminBEmail := mkUser(orgB, "Administrator")
	_, analystBEmail := mkUser(orgB, "Security Analyst")
	custom, customEmail := mkUser(orgA, "custom")
	var customRole string
	if e := adminDB.QueryRow("INSERT INTO roles(id,organization_id,name,system_defined) VALUES(gen_random_uuid(),$1,$2,false) RETURNING id", orgA, "Phase04 read "+suffix).Scan(&customRole); e != nil {
		t.Fatal(e)
	}
	if _, e := adminDB.Exec("INSERT INTO role_permissions(role_id,permission_id) SELECT $1,id FROM permissions WHERE name IN ('finding.read','target.read')", customRole); e != nil {
		t.Fatal(e)
	}
	if _, e := adminDB.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3)", orgA, custom, customRole); e != nil {
		t.Fatal(e)
	}
	gin.SetMode(gin.TestMode)
	router := NewRouter(runtimeDB.PingContext, slog.New(slog.NewTextHandler(io.Discard, nil)))
	NewAuthAPI(runtimeDB, "http://localhost:3001", t.TempDir(), false, 5, 15).Register(router)
	req := func(method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		var raw io.Reader
		if body != nil {
			data, _ := json.Marshal(body)
			raw = strings.NewReader(string(data))
		}
		r := httptest.NewRequest(method, path, raw)
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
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
	login := func(email string) *http.Cookie {
		w := req("POST", "/auth/login", map[string]string{"email": email, "password": "synthetic-phase04-password"}, nil)
		if w.Code != 200 {
			t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
		}
		for _, x := range w.Result().Cookies() {
			if x.Name == sessionCookie {
				return x
			}
		}
		t.Fatal("session cookie missing")
		return nil
	}
	ac, bc, sc, dc, cc := login(adminEmail), login(adminBEmail), login(analystEmail), login(developerEmail), login(customEmail)
	analystBCookie := login(analystBEmail)
	path := func(x string) string { return "/organizations/" + orgA + x }
	idFrom := func(w *httptest.ResponseRecorder) string {
		t.Helper()
		var x struct{ Data struct{ ID string } }
		if json.Unmarshal(w.Body.Bytes(), &x) != nil || !uuidPattern.MatchString(x.Data.ID) {
			t.Fatalf("missing id: %d %s", w.Code, w.Body.String())
		}
		return x.Data.ID
	}
	if req("POST", path("/assets"), map[string]string{"name": "denied", "kind": "web"}, ac).Code != 403 {
		t.Fatal("admin asset mutation allowed")
	}
	asset := idFrom(req("POST", path("/assets"), map[string]string{"name": "Synthetic app", "kind": "web"}, sc))
	if req("GET", path("/assets/"+asset), nil, sc).Code != 200 {
		t.Fatal("asset read denied")
	}
	if req("POST", "/organizations/"+orgB+"/targets", map[string]string{"assetID": asset, "name": "cross", "baseURL": "https://example.test/app"}, analystBCookie).Code == 201 {
		t.Fatal("cross-tenant asset accepted")
	}
	var outbound atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { outbound.Add(1) }))
	defer server.Close()
	base := server.URL + "/app"
	target := idFrom(req("POST", path("/targets"), map[string]string{"assetID": asset, "name": "Synthetic target", "baseURL": base}, sc))
	if req("GET", path("/targets/"+target), nil, sc).Code != 200 {
		t.Fatal("target read denied")
	}
	if req("GET", "/organizations/"+orgB+"/targets/"+target, nil, bc).Code == 200 {
		t.Fatal("cross-tenant target exposed")
	}
	from, until := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	scopeBody := map[string]any{"boundaryURL": base, "authorizationRef": "synthetic-owner-letter", "authorizingParty": "Synthetic asset owner", "validFrom": from, "validUntil": until}
	scope := idFrom(req("POST", path("/targets/"+target+"/scopes"), scopeBody, sc))
	if req("POST", path("/assessments"), map[string]string{"targetID": target}, sc).Code == 201 {
		t.Fatal("assessment without scope accepted")
	}
	if req("POST", path("/assessments"), map[string]string{"targetID": target, "scopeID": scope}, sc).Code == 201 {
		t.Fatal("draft scope assessment accepted")
	}
	if req("POST", "/organizations/"+orgB+"/targets/"+target+"/scopes/"+scope+"/approve", map[string]any{}, bc).Code == 200 {
		t.Fatal("foreign scope approved")
	}
	if req("POST", path("/targets/"+target+"/scopes/"+scope+"/approve"), map[string]any{}, ac).Code != 200 {
		t.Fatal("scope approval failed")
	}
	assessment := idFrom(req("POST", path("/assessments"), map[string]string{"targetID": target, "scopeID": scope}, sc))
	if req("GET", path("/targets/"+target+"/assessments"), nil, sc).Code != 200 {
		t.Fatal("target assessment history unavailable")
	}
	if req("POST", "/organizations/"+orgB+"/assessments", map[string]string{"targetID": target, "scopeID": scope}, bc).Code == 201 {
		t.Fatal("cross-tenant assessment accepted")
	}
	if req("POST", "/organizations/"+orgB+"/assessments", map[string]string{"targetID": target, "scopeID": scope}, analystBCookie).Code == 201 {
		t.Fatal("cross-tenant scope association accepted")
	}
	if req("POST", path("/targets/"+target+"/scopes"), map[string]any{"boundaryURL": base, "authorizationRef": "synthetic", "authorizingParty": "Owner", "validFrom": from, "validUntil": until, "activity": "active_scan"}, sc).Code == 201 {
		t.Fatal("unauthorized activity accepted")
	}
	var selfScope string
	if e := adminDB.QueryRow("INSERT INTO target_scopes(id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until,authorizing_party,created_by) VALUES(gen_random_uuid(),$1,$2,$3,'owner-ref',$4,$5,'Owner',$6) RETURNING id", orgA, target, base, from, until, adminA).Scan(&selfScope); e != nil {
		t.Fatal(e)
	}
	if req("POST", path("/targets/"+target+"/scopes/"+selfScope+"/approve"), map[string]any{}, ac).Code != 403 {
		t.Fatal("self approval accepted")
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	nuclei := func(rawURL string) string {
		record := map[string]any{"template-id": "synthetic-template", "info": map[string]any{"name": "Synthetic finding", "severity": "high", "description": "Original scanner description"}, "matched-at": rawURL, "method": "GET", "type": "http", "timestamp": stamp, "evidence": "synthetic evidence"}
		data, _ := json.Marshal(record)
		return string(data) + "\n"
	}
	importBody := func(report, format string) map[string]string {
		return map[string]string{"format": format, "sourceVersion": "synthetic-v1", "artifactRef": "synthetic-artifact", "report": report}
	}
	report := nuclei(base + "/item?a=1")
	if req("POST", path("/assessments/"+assessment+"/import"), importBody("bad json", "nuclei-jsonl"), sc).Code == 201 {
		t.Fatal("malformed import accepted")
	}
	if req("POST", path("/assessments/"+assessment+"/import"), importBody(nuclei(server.URL+"/outside"), "nuclei-jsonl"), sc).Code == 201 {
		t.Fatal("out-of-scope import accepted")
	}
	if req("POST", path("/assessments/"+assessment+"/import"), importBody(report+report, "nuclei-jsonl"), sc).Code == 201 {
		t.Fatal("duplicate occurrence accepted")
	}
	if req("POST", path("/assessments/"+assessment+"/import"), importBody(strings.Repeat("x", (1<<20)+1), "nuclei-jsonl"), sc).Code != 413 {
		t.Fatal("oversized import not rejected")
	}
	if w := req("POST", path("/assessments/"+assessment+"/import"), importBody(report, "nuclei-jsonl"), sc); w.Code != 201 {
		t.Fatalf("valid import %d %s", w.Code, w.Body.String())
	}
	if req("GET", path("/assessments/"+assessment+"/runs"), nil, sc).Code != 200 || req("GET", path("/assessments/"+assessment+"/history"), nil, sc).Code != 200 {
		t.Fatal("assessment run/history unavailable")
	}
	if w := req("POST", path("/assessments/"+assessment+"/import"), importBody(report, "nuclei-jsonl"), sc); w.Code != 200 {
		t.Fatalf("repeat import %d", w.Code)
	}
	newAssessment := func() string {
		return idFrom(req("POST", path("/assessments"), map[string]string{"targetID": target, "scopeID": scope}, sc))
	}
	second := newAssessment()
	if w := req("POST", path("/assessments/"+second+"/import"), importBody(nuclei(base+"/item?a=2"), "nuclei-jsonl"), sc); w.Code != 201 {
		t.Fatalf("second query import %d", w.Code)
	}
	third := newAssessment()
	zap := `{"created":"` + stamp + `","@version":"synthetic","site":[{"alerts":[{"pluginid":"synthetic-template","name":"Synthetic finding","riskcode":"3","instances":[{"uri":"` + base + `/item?a=1","method":"GET","param":"","evidence":"synthetic evidence"}]}]}]}`
	if w := req("POST", path("/assessments/"+third+"/import"), importBody(zap, "zap-traditional-json"), sc); w.Code != 201 {
		t.Fatalf("zap import %d %s", w.Code, w.Body.String())
	}
	fourth := newAssessment()
	if w := req("POST", path("/assessments/"+fourth+"/import"), importBody(report, "nuclei-jsonl"), sc); w.Code != 201 {
		t.Fatalf("repeat finding in new run %d", w.Code)
	}
	var findingCount int
	if e := adminDB.QueryRow("SELECT count(*) FROM findings WHERE organization_id=$1 AND target_id=$2", orgA, target).Scan(&findingCount); e != nil || findingCount != 3 {
		t.Fatalf("query/source identities merged: %d %v", findingCount, e)
	}
	cancelled := newAssessment()
	if req("POST", path("/assessments/"+cancelled+"/cancel"), map[string]any{}, sc).Code != 200 {
		t.Fatal("draft cancel denied")
	}
	if req("POST", path("/assessments/"+cancelled+"/import"), importBody(report, "nuclei-jsonl"), sc).Code == 201 {
		t.Fatal("cancelled assessment imported")
	}
	pending := newAssessment()
	var findingID string
	if e := adminDB.QueryRow("SELECT f.id FROM findings f JOIN vulnerability_definitions d ON d.organization_id=f.organization_id AND d.id=f.vulnerability_definition_id WHERE f.organization_id=$1 AND f.target_id=$2 AND d.namespace='nuclei' AND f.affected_endpoint LIKE '%a=1%' LIMIT 1", orgA, target).Scan(&findingID); e != nil {
		t.Fatal(e)
	}
	if req("GET", "/organizations/"+orgB+"/findings/"+findingID, nil, analystBCookie).Code != 404 {
		t.Fatal("cross-tenant finding exposed")
	}
	if response := req("GET", path("/findings?status=open&severity=high&page=1&limit=1&sort=title_asc&q=Synthetic"), nil, sc); response.Code != 200 {
		t.Fatalf("finding filter denied: %d %s", response.Code, response.Body.String())
	}
	if req("GET", path("/findings/"+findingID), nil, dc).Code != 404 {
		t.Fatal("unassigned developer accessed finding")
	}
	if req("GET", path("/findings/"+findingID), nil, cc).Code != 404 {
		t.Fatal("unassigned custom role accessed finding")
	}
	if _, e := adminDB.Exec("INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) VALUES(gen_random_uuid(),$1,$2,$3,'open')", orgA, findingID, developer); e != nil {
		t.Fatal(e)
	}
	if _, e := adminDB.Exec("INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) VALUES(gen_random_uuid(),$1,$2,$3,'open')", orgA, findingID, custom); e != nil {
		t.Fatal(e)
	}
	if req("GET", path("/findings/"+findingID), nil, dc).Code != 200 {
		t.Fatal("assigned developer read denied")
	}
	if req("GET", path("/findings/"+findingID), nil, cc).Code != 200 {
		t.Fatal("assigned custom read denied")
	}
	if req("PATCH", path("/findings/"+findingID+"/analysis"), map[string]string{"note": "not allowed"}, cc).Code != 403 {
		t.Fatal("custom mutation accepted")
	}
	if req("PATCH", path("/findings/"+findingID+"/analysis"), map[string]string{"note": "not allowed"}, ac).Code != 403 {
		t.Fatal("administrator finding mutation accepted")
	}
	if req("PATCH", path("/findings/"+findingID+"/analysis"), map[string]string{"severity": "low"}, sc).Code == 201 {
		t.Fatal("scanner severity overwritten")
	}
	if req("PATCH", path("/findings/"+findingID+"/analysis"), map[string]string{"note": "Analyst note"}, sc).Code != 201 {
		t.Fatal("analyst annotation failed")
	}
	if req("GET", path("/findings/"+findingID+"/history"), nil, sc).Code != 200 {
		t.Fatal("finding history unavailable")
	}
	if req("GET", path("/findings/"+findingID+"/occurrences"), nil, sc).Code != 200 {
		t.Fatal("occurrences unavailable")
	}
	if req("POST", path("/targets/"+target+"/scopes/"+scope+"/revoke"), map[string]any{}, ac).Code != 200 {
		t.Fatal("scope revoke failed")
	}
	if req("POST", path("/assessments/"+pending+"/import"), importBody(report, "nuclei-jsonl"), sc).Code == 201 {
		t.Fatal("revoked scope import accepted")
	}
	if req("POST", path("/assessments"), map[string]string{"targetID": target, "scopeID": scope}, sc).Code == 201 {
		t.Fatal("revoked scope authorized assessment")
	}
	if outbound.Load() != 0 {
		t.Fatal("import caused outbound network request")
	}
	var count int
	if e := adminDB.QueryRow("SELECT count(*) FROM finding_occurrences WHERE organization_id=$1 AND finding_id=$2", orgA, findingID).Scan(&count); e != nil || count != 2 {
		t.Fatal("duplicate or missing occurrence", count)
	}
	if e := adminDB.QueryRow("SELECT count(*) FROM audit_logs WHERE organization_id=$1 AND action='assessment.import'", orgA).Scan(&count); e != nil || count != 4 {
		t.Fatal("import audit missing")
	}
	var originalSeverity string
	if e := adminDB.QueryRow("SELECT original_severity FROM finding_occurrences WHERE organization_id=$1 AND finding_id=$2 LIMIT 1", orgA, findingID).Scan(&originalSeverity); e != nil || originalSeverity != "high" {
		t.Fatal("original severity lost")
	}
	if _, e := runtimeDB.Exec("UPDATE findings SET severity='low' WHERE organization_id=$1 AND id=$2", orgA, findingID); e == nil {
		t.Fatal("runtime changed original severity")
	}
	if req("POST", path("/assessments/"+assessment+"/scan"), map[string]any{}, sc).Code != 404 {
		t.Fatal("active scan route exposed")
	}
	if req("POST", path("/targets/"+target+"/archive"), map[string]any{}, sc).Code != 200 {
		t.Fatal("target archive denied after scope revocation")
	}
	if req("POST", path("/assets/"+asset+"/archive"), map[string]any{}, sc).Code != 200 {
		t.Fatal("asset archive denied after target archive")
	}
	if _, e := runtimeDB.Exec("CREATE TABLE phase04_forbidden(id int)"); e == nil {
		t.Fatal("runtime DDL allowed")
	}
}
