package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"vulnsight/api/internal/auth"
)

const sessionCookie = "vs_session"

var uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
var dummyHash, _ = auth.HashPassword("dummy-invalid-password-03")

type AuthAPI struct {
	db                 *sql.DB
	origin             string
	mailDir            string
	evidenceDir        string
	secure             bool
	loginFailureLimit  int
	loginWindowMinutes int
}

func NewAuthAPI(db *sql.DB, origin, mailDir string, secure bool, failureLimit, windowMinutes int) *AuthAPI {
	return &AuthAPI{db: db, origin: strings.TrimRight(origin, "/"), mailDir: mailDir, evidenceDir: os.Getenv("EVIDENCE_DIR"), secure: secure, loginFailureLimit: failureLimit, loginWindowMinutes: windowMinutes}
}

func (a *AuthAPI) Register(r *gin.Engine) {
	r.Use(a.originGuard)
	r.POST("/auth/login", a.login)
	r.POST("/auth/recovery", a.recovery)
	r.POST("/auth/reset", a.reset)
	r.POST("/auth/invitations/accept", a.acceptInvitation)
	protected := r.Group("/")
	protected.Use(a.authenticate)
	protected.POST("/auth/logout", a.logout)
	protected.GET("/auth/me", a.me)
	protected.POST("/auth/password", a.changePassword)
	tenant := protected.Group("/organizations/:organizationID")
	tenant.Use(a.membership)
	tenant.GET("", a.organization)
	tenant.GET("/permissions", a.myPermissions)
	tenant.GET("/members", a.require("member.read"), a.members)
	tenant.PATCH("/members/:userID", a.require("member.suspend"), a.memberStatus)
	tenant.POST("/invitations", a.require("member.invite"), a.invite)
	tenant.GET("/roles", a.require("role.list"), a.roles)
	tenant.POST("/roles", a.require("role.create"), a.createRole)
	tenant.GET("/roles/history", a.require("role.read"), a.roleHistory)
	tenant.GET("/roles/:roleID", a.require("role.read"), a.role)
	tenant.PATCH("/roles/:roleID", a.require("role.update"), a.updateRole)
	tenant.PUT("/roles/:roleID/permissions", a.require("role.permissions.update"), a.updateRolePermissions)
	tenant.POST("/roles/:roleID/archive", a.require("role.archive"), a.archiveRole)
	tenant.GET("/role-assignments", a.require("role.assignment.read"), a.assignments)
	tenant.POST("/role-assignments", a.require("role.assignment.create"), a.assignRole)
	tenant.DELETE("/role-assignments/:userID/:roleID", a.require("role.assignment.revoke"), a.revokeRole)
	a.registerOperations(tenant)
}

func fail(c *gin.Context, code int, name, message string) {
	c.AbortWithStatusJSON(code, gin.H{"status": "error", "error": gin.H{"code": name, "message": message}})
}

func (a *AuthAPI) originGuard(c *gin.Context) {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions {
		if a.origin == "" || c.GetHeader("Origin") != a.origin {
			fail(c, http.StatusForbidden, "CSRF_DENIED", "Request origin is not allowed")
			return
		}
	}
	c.Next()
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func (a *AuthAPI) cookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode})
}

func (a *AuthAPI) authenticate(c *gin.Context) {
	token, err := c.Cookie(sessionCookie)
	if err != nil || len(token) != 43 {
		fail(c, 401, "UNAUTHORIZED", "Authentication required")
		return
	}
	var id string
	err = a.db.QueryRowContext(c.Request.Context(), "UPDATE sessions SET last_seen_at=now() WHERE token_hash=$1 AND revoked_at IS NULL AND expires_at>now() AND last_seen_at>now()-interval '30 minutes' RETURNING user_id", digest(token)).Scan(&id)
	if err != nil {
		fail(c, 401, "UNAUTHORIZED", "Authentication required")
		return
	}
	var active bool
	if err = a.db.QueryRowContext(c.Request.Context(), "SELECT active FROM users WHERE id=$1", id).Scan(&active); err != nil || !active {
		fail(c, 401, "UNAUTHORIZED", "Authentication required")
		return
	}
	c.Set("userID", id)
	c.Set("sessionDigest", digest(token))
	c.Next()
}

func userID(c *gin.Context) string { return c.GetString("userID") }
func orgID(c *gin.Context) string  { return c.GetString("organizationID") }

func (a *AuthAPI) membership(c *gin.Context) {
	id := c.Param("organizationID")
	if !uuidPattern.MatchString(id) {
		fail(c, 404, "NOT_FOUND", "Organization not found")
		return
	}
	var active bool
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT active FROM organization_members WHERE organization_id=$1 AND user_id=$2", id, userID(c)).Scan(&active)
	if err != nil || !active {
		fail(c, 404, "NOT_FOUND", "Organization not found")
		return
	}
	c.Set("organizationID", id)
	c.Next()
}

func (a *AuthAPI) require(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var allowed bool
		err := a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM member_roles mr JOIN roles r ON r.id=mr.role_id AND r.status='ACTIVE' JOIN role_permissions rp ON rp.role_id=r.id JOIN permissions p ON p.id=rp.permission_id WHERE mr.organization_id=$1 AND mr.user_id=$2 AND p.name=$3 AND (r.system_defined OR r.organization_id=mr.organization_id))", orgID(c), userID(c), permission).Scan(&allowed)
		if err != nil || !allowed {
			fail(c, 403, "FORBIDDEN", "Permission denied")
			return
		}
		c.Next()
	}
}

func sourceDigest(c *gin.Context) string {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		host = c.Request.RemoteAddr
	}
	return digest(host)
}

func (a *AuthAPI) auditAuth(ctx context.Context, org, user, action, outcome, email, source string) error {
	var orgArg, userArg any
	if org != "" {
		orgArg = org
	}
	if user != "" {
		userArg = user
	}
	_, err := a.db.ExecContext(ctx, "INSERT INTO auth_audit_events(organization_id,user_id,action,outcome,email_digest,source_digest) VALUES($1,$2,$3,$4,$5,$6)", orgArg, userArg, action, outcome, email, source)
	return err
}

func (a *AuthAPI) login(c *gin.Context) {
	var input struct{ Email, Password string }
	if c.ShouldBindJSON(&input) != nil {
		fail(c, 400, "INVALID_INPUT", "Invalid login request")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 254 || !strings.Contains(email, "@") || len(input.Password) > 1024 {
		fail(c, 400, "INVALID_INPUT", "Invalid login request")
		return
	}
	emailHash, sourceHash := digest(email), sourceDigest(c)
	var failures int
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT count(*) FROM auth_audit_events WHERE outcome='failure' AND action='login' AND occurred_at>now()-($3::int * interval '1 minute') AND (email_digest=$1 OR source_digest=$2)", emailHash, sourceHash, a.loginWindowMinutes).Scan(&failures)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if failures >= a.loginFailureLimit {
		_ = a.auditAuth(c.Request.Context(), "", "", "login_limited", "denied", emailHash, sourceHash)
		fail(c, 429, "RATE_LIMITED", "Try again later")
		return
	}
	var id, encoded string
	var active bool
	err = a.db.QueryRowContext(c.Request.Context(), "SELECT id,password_hash,active FROM users WHERE email=$1", email).Scan(&id, &encoded, &active)
	if err != nil {
		encoded = dummyHash
	}
	if !(auth.VerifyPassword(encoded, input.Password) && err == nil && active) {
		if a.auditAuth(c.Request.Context(), "", "", "login", "failure", emailHash, sourceHash) != nil {
			fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
			return
		}
		fail(c, 401, "INVALID_CREDENTIALS", "Invalid credentials")
		return
	}
	token, err := randomToken()
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO sessions(id,user_id,token_hash,expires_at) VALUES(gen_random_uuid(),$1,$2,now()+interval '8 hours')", id, digest(token)); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "INSERT INTO auth_audit_events(user_id,action,outcome,email_digest,source_digest) VALUES($1,'login','success',$2,$3)", id, emailHash, sourceHash); err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	if tx.Commit() != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	a.cookie(c, token, 8*60*60)
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) logout(c *gin.Context) {
	_, err := a.db.ExecContext(c.Request.Context(), "UPDATE sessions SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL", c.GetString("sessionDigest"))
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	_ = a.auditAuth(c.Request.Context(), "", userID(c), "logout", "success", "", sourceDigest(c))
	a.cookie(c, "", -1)
	c.JSON(200, gin.H{"status": "ok"})
}

func (a *AuthAPI) me(c *gin.Context) {
	var email string
	if a.db.QueryRowContext(c.Request.Context(), "SELECT email FROM users WHERE id=$1", userID(c)).Scan(&email) != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT o.id,o.name FROM organizations o JOIN organization_members m ON m.organization_id=o.id WHERE m.user_id=$1 AND m.active ORDER BY o.name", userID(c))
	if err != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	defer rows.Close()
	organizations := make([]gin.H, 0)
	for rows.Next() {
		var id, name string
		if rows.Scan(&id, &name) != nil {
			fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
			return
		}
		organizations = append(organizations, gin.H{"id": id, "name": name})
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": userID(c), "email": email, "organizations": organizations}})
}

func (a *AuthAPI) organization(c *gin.Context) {
	var name string
	if a.db.QueryRowContext(c.Request.Context(), "SELECT name FROM organizations WHERE id=$1", orgID(c)).Scan(&name) != nil {
		fail(c, 503, "AUTH_UNAVAILABLE", "Authentication unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": orgID(c), "name": name}})
}

func sendLocalMail(dir, recipient, subject, link string) error {
	if dir == "" {
		return errors.New("local mail transport is not configured")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	token, err := randomToken()
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, digest(token)+".txt"), []byte(fmt.Sprintf("To: %s\nSubject: %s\n\n%s\n", recipient, subject, link)), 0600)
}
