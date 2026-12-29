package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"vulnsight/api/internal/auth"
	"vulnsight/api/internal/persistence"
)

type lockedBuffer struct {
	mu   sync.Mutex
	body bytes.Buffer
}

func TestHTTPSCookieFlags(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)
	NewAuthAPI(nil, "https://portal.example.test", "", true, 5, 15).cookie(context, "synthetic", 60)
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("HTTPS session cookie security flags missing")
	}
}

func (b *lockedBuffer) Write(value []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.body.Write(value)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.body.String()
}

func TestPhase03Security(t *testing.T) {
	adminDSN, runtimeDSN := os.Getenv("TEST_PHASE03_ADMIN_DSN"), os.Getenv("TEST_PHASE03_RUNTIME_DSN")
	if adminDSN == "" || runtimeDSN == "" {
		t.Skip("isolated PostgreSQL 17 test DSNs required")
	}
	if !strings.Contains(adminDSN, "phase03_test") || !strings.Contains(runtimeDSN, "phase03_test") {
		t.Fatal("refusing to run outside a phase03_test database")
	}
	adminDB, err := sql.Open("pgx", adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()
	runtimeDB, err := sql.Open("pgx", runtimeDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimeDB.Close()
	if err = runtimeDB.Ping(); err != nil {
		t.Fatal(err)
	}
	suffix, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	suffix = strings.ToLower(suffix[:12])
	createOrg := func(name string) string {
		t.Helper()
		var id string
		if err := adminDB.QueryRow("INSERT INTO organizations(id,name) VALUES(gen_random_uuid(),$1) RETURNING id", name+suffix).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	orgA, orgB := createOrg("Phase03 A "), createOrg("Phase03 B ")
	password := "synthetic-password-2026"
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	createUser := func(local, org, role string) (string, string) {
		t.Helper()
		email := local + suffix + "@example.test"
		var id string
		if err := adminDB.QueryRow("INSERT INTO users(id,email,password_hash) VALUES(gen_random_uuid(),$1,$2) RETURNING id", email, hash).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := adminDB.Exec("INSERT INTO organization_members(organization_id,user_id) VALUES($1,$2)", org, id); err != nil {
			t.Fatal(err)
		}
		if _, err := adminDB.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) SELECT $1,$2,id FROM roles WHERE name=$3 AND system_defined", org, id, role); err != nil {
			t.Fatal(err)
		}
		return id, email
	}
	adminA, emailA := createUser("admina", orgA, "Administrator")
	adminB, emailB := createUser("adminb", orgB, "Administrator")
	analyst, emailAnalyst := createUser("analyst", orgA, "Security Analyst")
	developer, emailDev := createUser("developer", orgA, "Developer")
	var assetID, targetID, definitionID, findingID string
	if err := adminDB.QueryRow("INSERT INTO assets(id,organization_id,name,kind) VALUES(gen_random_uuid(),$1,$2,'web') RETURNING id", orgA, "synthetic asset "+suffix).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	if err := adminDB.QueryRow("INSERT INTO targets(id,organization_id,asset_id,name,base_url,status) VALUES(gen_random_uuid(),$1,$2,$3,$4,'authorized') RETURNING id", orgA, assetID, "synthetic target "+suffix, "https://example.test/"+suffix).Scan(&targetID); err != nil {
		t.Fatal(err)
	}
	if err := adminDB.QueryRow("INSERT INTO vulnerability_definitions(id,organization_id,namespace,identifier,title) VALUES(gen_random_uuid(),$1,'synthetic',$2,'synthetic vulnerability') RETURNING id", orgA, suffix).Scan(&definitionID); err != nil {
		t.Fatal(err)
	}
	if err := adminDB.QueryRow("INSERT INTO findings(id,organization_id,target_id,vulnerability_definition_id,title,affected_endpoint,fingerprint_version,fingerprint,status,first_seen_at,last_seen_at) VALUES(gen_random_uuid(),$1,$2,$3,'synthetic finding',$4,'v1',$5,'open',now(),now()) RETURNING id", orgA, targetID, definitionID, "https://example.test/"+suffix, suffix).Scan(&findingID); err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status) VALUES(gen_random_uuid(),$1,$2,$3,'open')", orgA, findingID, developer); err != nil {
		t.Fatal(err)
	}
	gormDB, err := gorm.Open(postgres.Open(adminDSN), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	store := persistence.New(gormDB)
	if err := store.InTenantTransaction(t.Context(), orgA, func(tx *persistence.TenantTx) error {
		_, err := tx.AssignedFindingByID(findingID, developer)
		return err
	}); err != nil {
		t.Fatalf("assigned finding denied: %v", err)
	}
	for _, caseID := range []struct{ org, user string }{{orgA, analyst}, {orgB, developer}} {
		err := store.InTenantTransaction(t.Context(), caseID.org, func(tx *persistence.TenantTx) error {
			_, err := tx.AssignedFindingByID(findingID, caseID.user)
			return err
		})
		var dbError *persistence.DBError
		if !errors.As(err, &dbError) || dbError.Kind != persistence.NotFound {
			t.Fatal("unassigned or cross-tenant finding exposed")
		}
	}
	gin.SetMode(gin.TestMode)
	var logOutput lockedBuffer
	router := NewRouter(runtimeDB.PingContext, slog.New(slog.NewTextHandler(&logOutput, nil)))
	mailDir := t.TempDir()
	NewAuthAPI(runtimeDB, "http://localhost:3001", mailDir, false, 5, 15).Register(router)
	request := func(method, path string, body any, cookie *http.Cookie, source string) *httptest.ResponseRecorder {
		t.Helper()
		var reader io.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			reader = strings.NewReader(string(raw))
		}
		req := httptest.NewRequest(method, path, reader)
		req.RemoteAddr = source + "-" + suffix + ":1234"
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if method != http.MethodGet {
			req.Header.Set("Origin", "http://localhost:3001")
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		return response
	}
	login := func(email, pass, source string) (*http.Cookie, int) {
		t.Helper()
		response := request("POST", "/auth/login", map[string]string{"email": email, "password": pass}, nil, source)
		for _, cookie := range response.Result().Cookies() {
			if cookie.Name == sessionCookie {
				return cookie, response.Code
			}
		}
		return nil, response.Code
	}
	cookieA, code := login(emailA, password, "192.0.2.10")
	if code != 200 || cookieA == nil {
		t.Fatalf("valid login: %d", code)
	}
	if cookieA.HttpOnly != true || cookieA.SameSite != http.SameSiteLaxMode {
		t.Fatal("cookie security flags missing")
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("current user unavailable")
	}
	if strings.Contains(request("GET", "/auth/me", nil, cookieA, "192.0.2.10").Body.String(), "password_hash") {
		t.Fatal("password hash exposed")
	}
	if _, code = login(emailA, "incorrect", "192.0.2.11"); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	if _, code = login("unknown"+suffix+"@example.test", password, "192.0.2.12"); code != 401 {
		t.Fatalf("unknown user: %d", code)
	}
	if request("GET", "/auth/me", nil, nil, "192.0.2.13").Code != 401 {
		t.Fatal("unprotected current-user route")
	}
	if request("GET", "/organizations/"+orgB+"/roles", nil, cookieA, "192.0.2.10").Code != 404 {
		t.Fatal("cross-tenant membership access")
	}
	if request("GET", "/organizations/"+orgA+"/roles", nil, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("admin role list denied")
	}
	analystCookie, code := login(emailAnalyst, password, "192.0.2.14")
	if code != 200 {
		t.Fatal("analyst login failed")
	}
	if request("POST", "/organizations/"+orgA+"/roles", map[string]string{"name": "Unauthorized"}, analystCookie, "192.0.2.14").Code != 403 {
		t.Fatal("analyst created role")
	}
	developerCookie, code := login(emailDev, password, "192.0.2.15")
	if code != 200 {
		t.Fatal("developer login failed")
	}
	if request("GET", "/organizations/"+orgA+"/roles", nil, developerCookie, "192.0.2.15").Code != 403 {
		t.Fatal("developer accessed role admin")
	}
	forged := httptest.NewRequest("GET", "/organizations/"+orgA+"/roles", nil)
	forged.AddCookie(analystCookie)
	forged.Header.Set("X-Role", "Administrator")
	forged.Header.Set("X-Organization-ID", orgA)
	forgedResponse := httptest.NewRecorder()
	router.ServeHTTP(forgedResponse, forged)
	if forgedResponse.Code != 403 {
		t.Fatal("forged client role accepted")
	}
	if request("GET", "/auth/me", nil, &http.Cookie{Name: sessionCookie, Value: strings.Repeat("x", 43)}, "192.0.2.15").Code != 401 {
		t.Fatal("forged session accepted")
	}
	create := request("POST", "/organizations/"+orgA+"/roles", map[string]string{"name": "Assigned Reads", "description": "synthetic"}, cookieA, "192.0.2.10")
	if create.Code != 201 {
		t.Fatalf("create role: %d %s", create.Code, create.Body.String())
	}
	var created struct{ Data struct{ ID string } }
	if json.Unmarshal(create.Body.Bytes(), &created) != nil || !uuidPattern.MatchString(created.Data.ID) {
		t.Fatal("role id unavailable")
	}
	roleID := created.Data.ID
	if request("PATCH", "/organizations/"+orgA+"/roles/"+roleID, map[string]string{"name": "Assigned Context", "description": "synthetic"}, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("custom role update failed")
	}
	if request("PUT", "/organizations/"+orgA+"/roles/"+roleID+"/permissions", map[string]any{"permissions": []string{"finding.read", "remediation.read"}}, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("delegable grant failed")
	}
	if request("PUT", "/organizations/"+orgA+"/roles/"+roleID+"/permissions", map[string]any{"permissions": []string{"role.create"}}, cookieA, "192.0.2.10").Code != 403 {
		t.Fatal("non-delegable grant accepted")
	}
	var protectedPermission string
	if err := adminDB.QueryRow("SELECT id FROM permissions WHERE name='role.create'").Scan(&protectedPermission); err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("INSERT INTO role_permissions(role_id,permission_id) VALUES($1,$2)", roleID, protectedPermission); err == nil {
		t.Fatal("database accepted non-delegable custom grant")
	}
	if _, err := adminDB.Exec("INSERT INTO member_roles(organization_id,user_id,role_id) VALUES($1,$2,$3)", orgB, adminB, roleID); err == nil {
		t.Fatal("database accepted cross-tenant custom role")
	}
	if request("PATCH", "/organizations/"+orgA+"/roles/"+roleID, map[string]string{"name": "Cross"}, nil, "192.0.2.16").Code != 401 {
		t.Fatal("unauthenticated role update accepted")
	}
	adminBCookie, code := login(emailB, password, "192.0.2.17")
	if code != 200 {
		t.Fatal("second admin login failed")
	}
	if request("PATCH", "/organizations/"+orgB+"/roles/"+roleID, map[string]string{"name": "Cross"}, adminBCookie, "192.0.2.17").Code != 404 {
		t.Fatal("foreign role modification accepted")
	}
	var systemID string
	if err := adminDB.QueryRow("SELECT id FROM roles WHERE name='Security Analyst' AND system_defined").Scan(&systemID); err != nil {
		t.Fatal(err)
	}
	if request("PATCH", "/organizations/"+orgA+"/roles/"+systemID, map[string]string{"name": "Unsafe"}, cookieA, "192.0.2.10").Code == 200 {
		t.Fatal("system role changed")
	}
	if _, err := adminDB.Exec("UPDATE roles SET name='Unsafe' WHERE id=$1", systemID); err == nil {
		t.Fatal("database changed system role")
	}
	if _, err := adminDB.Exec("INSERT INTO roles(id,name,system_defined) VALUES(gen_random_uuid(),'Unsafe Global',true)"); err == nil {
		t.Fatal("database created unapproved system role")
	}
	csrf := httptest.NewRequest("POST", "/organizations/"+orgA+"/roles", strings.NewReader("{\"name\":\"CSRF\"}"))
	csrf.Header.Set("Content-Type", "application/json")
	csrf.AddCookie(cookieA)
	csrfResponse := httptest.NewRecorder()
	router.ServeHTTP(csrfResponse, csrf)
	if csrfResponse.Code != 403 {
		t.Fatal("cross-site request accepted")
	}
	assign := map[string]string{"userID": analyst, "roleID": roleID}
	if request("POST", "/organizations/"+orgA+"/role-assignments", assign, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("custom role assignment failed")
	}
	if request("POST", "/organizations/"+orgB+"/role-assignments", assign, adminBCookie, "192.0.2.17").Code == 200 {
		t.Fatal("cross-tenant assignment accepted")
	}
	if request("POST", "/organizations/"+orgA+"/role-assignments", map[string]string{"userID": developer, "roleID": systemID}, cookieA, "192.0.2.10").Code != 409 {
		t.Fatal("conflicting canonical role accepted")
	}
	if request("POST", "/organizations/"+orgA+"/role-assignments", map[string]string{"userID": adminA, "roleID": roleID}, cookieA, "192.0.2.10").Code != 403 {
		t.Fatal("self role change accepted")
	}
	if request("POST", "/organizations/"+orgA+"/roles/"+roleID+"/archive", map[string]any{}, cookieA, "192.0.2.10").Code != 409 {
		t.Fatal("assigned role archived")
	}
	if response := request("DELETE", "/organizations/"+orgA+"/role-assignments/"+analyst+"/"+roleID, nil, cookieA, "192.0.2.10"); response.Code != 200 {
		t.Fatalf("custom role revoke failed: %d %s", response.Code, response.Body.String())
	}
	if request("POST", "/organizations/"+orgA+"/roles/"+roleID+"/archive", map[string]any{}, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("unused role archive failed")
	}
	if request("POST", "/organizations/"+orgA+"/role-assignments", assign, cookieA, "192.0.2.10").Code == 200 {
		t.Fatal("archived role assigned")
	}
	if request("GET", "/organizations/"+orgA+"/roles/history", nil, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("role history unavailable")
	}
	if request("DELETE", "/organizations/"+orgA+"/role-assignments/"+adminA+"/"+systemID, nil, cookieA, "192.0.2.10").Code != 403 {
		t.Fatal("self demotion accepted")
	}
	if request("PATCH", "/organizations/"+orgA+"/members/"+analyst, map[string]bool{"active": false}, analystCookie, "192.0.2.14").Code != 403 {
		t.Fatal("analyst changed membership status")
	}
	if request("PATCH", "/organizations/"+orgA+"/members/"+analyst, map[string]bool{"active": false}, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("administrator could not suspend membership")
	}
	if request("GET", "/organizations/"+orgA, nil, analystCookie, "192.0.2.14").Code != 404 {
		t.Fatal("suspended membership kept access")
	}
	if _, err := adminDB.Exec("UPDATE users SET active=false WHERE id=$1", adminB); err != nil {
		t.Fatal(err)
	}
	if _, code = login(emailB, password, "192.0.2.18"); code != 401 {
		t.Fatal("suspended account logged in")
	}
	if request("GET", "/auth/me", nil, adminBCookie, "192.0.2.17").Code != 401 {
		t.Fatal("suspended account kept session")
	}
	if request("POST", "/auth/logout", map[string]any{}, cookieA, "192.0.2.10").Code != 200 {
		t.Fatal("logout failed")
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.10").Code != 401 {
		t.Fatal("logout session stayed valid")
	}
	var auditCount int
	if err := adminDB.QueryRow("SELECT count(*) FROM auth_audit_events WHERE user_id=$1 AND action='login'", adminA).Scan(&auditCount); err != nil || auditCount == 0 {
		t.Fatal("authentication audit missing")
	}
	if err := adminDB.QueryRow("SELECT count(*) FROM audit_logs WHERE organization_id=$1 AND action='role.create'", orgA).Scan(&auditCount); err != nil || auditCount == 0 {
		t.Fatal("role audit missing")
	}
	if strings.Contains(logOutput.String(), password) || strings.Contains(logOutput.String(), cookieA.Value) {
		t.Fatal("credentials or token logged")
	}
	cookieA, code = login(emailA, password, "192.0.2.20")
	if code != 200 {
		t.Fatal("fresh admin login failed")
	}
	if _, err := adminDB.Exec("UPDATE sessions SET created_at=now()-interval '2 days',expires_at=now()-interval '1 day' WHERE token_hash=$1", digest(cookieA.Value)); err != nil {
		t.Fatal(err)
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.20").Code != 401 {
		t.Fatal("expired session accepted")
	}
	cookieA, code = login(emailA, password, "192.0.2.20")
	if code != 200 {
		t.Fatal("fresh admin login failed")
	}
	if _, err := adminDB.Exec("UPDATE sessions SET last_seen_at=now()-interval '31 minutes' WHERE token_hash=$1", digest(cookieA.Value)); err != nil {
		t.Fatal(err)
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.20").Code != 401 {
		t.Fatal("idle session accepted")
	}
	cookieA, code = login(emailA, password, "192.0.2.21")
	if code != 200 {
		t.Fatal("fresh admin login failed")
	}
	if _, err := adminDB.Exec("UPDATE sessions SET revoked_at=now() WHERE token_hash=$1", digest(cookieA.Value)); err != nil {
		t.Fatal(err)
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.21").Code != 401 {
		t.Fatal("revoked session accepted")
	}
	cookieA, code = login(emailA, password, "192.0.2.22")
	if code != 200 {
		t.Fatal("fresh admin login failed")
	}
	for i := 0; i < 5; i++ {
		if _, code = login("ratelimit"+suffix+"@example.test", "incorrect", "ratelimit-"+suffix); code != 401 {
			t.Fatalf("rate limit setup %d: %d", i, code)
		}
	}
	if _, code = login("ratelimit"+suffix+"@example.test", "incorrect", "ratelimit-"+suffix); code != 429 {
		t.Fatal("rate limit missing")
	}
	unknownRecovery := request("POST", "/auth/recovery", map[string]string{"email": "unknown" + suffix + "@example.test"}, nil, "192.0.2.24")
	if response := request("POST", "/auth/recovery", map[string]string{"email": emailA}, nil, "192.0.2.24"); response.Code != 200 || unknownRecovery.Code != 200 || response.Body.String() != unknownRecovery.Body.String() {
		t.Fatalf("recovery: %d %s", response.Code, response.Body.String())
	}
	findToken := func(recipient, subject string) string {
		t.Helper()
		entries, err := os.ReadDir(mailDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			body, err := os.ReadFile(filepath.Join(mailDir, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			content := string(body)
			if strings.Contains(content, "To: "+recipient+"\n") && strings.Contains(content, "Subject: "+subject+"\n") {
				pieces := strings.SplitN(content, "token=", 2)
				if len(pieces) == 2 {
					return strings.TrimSpace(pieces[1])
				}
			}
		}
		t.Fatal("synthetic mail token unavailable")
		return ""
	}
	resetToken := findToken(emailA, "VulnSight password reset")
	newPassword := "synthetic-updated-password-2026"
	if request("POST", "/auth/reset", map[string]string{"token": resetToken, "password": newPassword}, nil, "192.0.2.24").Code != 200 {
		t.Fatal("password reset failed")
	}
	if request("POST", "/auth/reset", map[string]string{"token": resetToken, "password": newPassword}, nil, "192.0.2.24").Code == 200 {
		t.Fatal("reset token replay accepted")
	}
	expiredReset, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("INSERT INTO password_resets(user_id,token_hash,expires_at) VALUES($1,$2,now()-interval '1 second')", adminA, digest(expiredReset)); err != nil {
		t.Fatal(err)
	}
	if request("POST", "/auth/reset", map[string]string{"token": expiredReset, "password": newPassword}, nil, "192.0.2.24").Code == 200 {
		t.Fatal("expired reset token accepted")
	}
	if request("GET", "/auth/me", nil, cookieA, "192.0.2.22").Code != 401 {
		t.Fatal("reset did not revoke session")
	}
	if _, code = login(emailA, password, "192.0.2.25"); code != 401 {
		t.Fatal("old password still works")
	}
	cookieA, code = login(emailA, newPassword, "192.0.2.26")
	if code != 200 {
		t.Fatal("new password login failed")
	}
	var developerRole string
	if err := adminDB.QueryRow("SELECT id FROM roles WHERE name='Developer' AND system_defined").Scan(&developerRole); err != nil {
		t.Fatal(err)
	}
	invitedEmail := "invited" + suffix + "@example.test"
	if response := request("POST", "/organizations/"+orgA+"/invitations", map[string]string{"email": invitedEmail, "roleID": developerRole}, cookieA, "192.0.2.26"); response.Code != 201 {
		t.Fatalf("invitation: %d %s", response.Code, response.Body.String())
	}
	inviteToken := findToken(invitedEmail, "VulnSight invitation")
	invitedPassword := "synthetic-invited-password-2026"
	if request("POST", "/auth/invitations/accept", map[string]string{"token": inviteToken, "password": invitedPassword}, nil, "192.0.2.27").Code != 200 {
		t.Fatal("invitation acceptance failed")
	}
	if request("POST", "/auth/invitations/accept", map[string]string{"token": inviteToken, "password": invitedPassword}, nil, "192.0.2.27").Code == 200 {
		t.Fatal("invitation replay accepted")
	}
	expiredInvite, err := randomToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.Exec("INSERT INTO invitations(organization_id,email,role_id,inviter_id,token_hash,expires_at) VALUES($1,$2,$3,$4,$5,now()-interval '1 second')", orgA, "expired"+suffix+"@example.test", developerRole, adminA, digest(expiredInvite)); err != nil {
		t.Fatal(err)
	}
	if request("POST", "/auth/invitations/accept", map[string]string{"token": expiredInvite, "password": invitedPassword}, nil, "192.0.2.27").Code == 200 {
		t.Fatal("expired invitation accepted")
	}
	if err := adminDB.QueryRow("SELECT count(*) FROM auth_audit_events WHERE organization_id=$1 AND action='invitation_expired'", orgA).Scan(&auditCount); err != nil || auditCount == 0 {
		t.Fatal("expired invitation audit missing")
	}
	invitedCookie, code := login(invitedEmail, invitedPassword, "192.0.2.28")
	if code != 200 || request("GET", "/organizations/"+orgA, nil, invitedCookie, "192.0.2.28").Code != 200 {
		t.Fatal("invited member access failed")
	}
	if response := request("POST", "/auth/password", map[string]string{"currentPassword": invitedPassword, "newPassword": "synthetic-changed-password-2026"}, invitedCookie, "192.0.2.28"); response.Code != 200 {
		t.Fatalf("password change: %d %s", response.Code, response.Body.String())
	}
	if request("GET", "/auth/me", nil, invitedCookie, "192.0.2.28").Code != 401 {
		t.Fatal("password change did not revoke session")
	}
	if _, err := runtimeDB.Exec("CREATE TABLE phase03_forbidden_ddl(id int)"); err == nil {
		t.Fatal("runtime role created a table")
	}
	if _, err := runtimeDB.Exec("ALTER TABLE users ADD COLUMN phase03_forbidden_column int"); err == nil {
		t.Fatal("runtime role altered a table")
	}
	var grantOption bool
	if err := runtimeDB.QueryRow("SELECT has_table_privilege(current_user,'users','SELECT WITH GRANT OPTION')").Scan(&grantOption); err != nil || grantOption {
		t.Fatal("runtime role can delegate table access")
	}
	if _, err := runtimeDB.Exec("UPDATE permissions SET delegable=true WHERE name='role.create'"); err == nil {
		t.Fatal("runtime role changed permission catalogue")
	}
	var super, createDB, createRole, bypass, owns bool
	if err := runtimeDB.QueryRow("SELECT rolsuper,rolcreatedb,rolcreaterole,rolbypassrls FROM pg_roles WHERE rolname=current_user").Scan(&super, &createDB, &createRole, &bypass); err != nil || super || createDB || createRole || bypass {
		t.Fatal("runtime role has elevated attributes")
	}
	if err := runtimeDB.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_tables WHERE schemaname='public' AND tableowner=current_user)").Scan(&owns); err != nil || owns {
		t.Fatal("runtime role owns tables")
	}
	adminC, emailC := createUser("adminc", orgA, "Administrator")
	cookieC, code := login(emailC, password, "192.0.2.29")
	if code != 200 {
		t.Fatal("second organization admin login failed")
	}
	var adminRole string
	if err := adminDB.QueryRow("SELECT id FROM roles WHERE name='Administrator' AND system_defined").Scan(&adminRole); err != nil {
		t.Fatal(err)
	}
	var wait sync.WaitGroup
	wait.Add(2)
	statuses := make(chan int, 2)
	go func() {
		defer wait.Done()
		statuses <- request("DELETE", "/organizations/"+orgA+"/role-assignments/"+adminC+"/"+adminRole, nil, cookieA, "192.0.2.26").Code
	}()
	go func() {
		defer wait.Done()
		statuses <- request("DELETE", "/organizations/"+orgA+"/role-assignments/"+adminA+"/"+adminRole, nil, cookieC, "192.0.2.29").Code
	}()
	wait.Wait()
	close(statuses)
	successes := 0
	for status := range statuses {
		if status == 200 {
			successes++
		}
	}
	if successes != 1 {
		t.Fatal("concurrent last Administrator protection failed")
	}
	var admins int
	if err := adminDB.QueryRow("SELECT count(*) FROM member_roles WHERE organization_id=$1 AND role_id=$2", orgA, adminRole).Scan(&admins); err != nil || admins != 1 {
		t.Fatal("last Administrator was removed")
	}
	var adminAHasRole bool
	if err := adminDB.QueryRow("SELECT EXISTS(SELECT 1 FROM member_roles WHERE organization_id=$1 AND user_id=$2 AND role_id=$3)", orgA, adminA, adminRole).Scan(&adminAHasRole); err != nil {
		t.Fatal(err)
	}
	removedCookie := cookieC
	if !adminAHasRole {
		removedCookie = cookieA
	}
	if request("GET", "/organizations/"+orgA+"/roles", nil, removedCookie, "192.0.2.30").Code != 403 {
		t.Fatal("removed role retained permission through session")
	}
	// Synthetic mail proves local transport and token flow, not external mailbox delivery.
}
