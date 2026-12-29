package httpapi

import (
	"database/sql"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func inBoundary(raw, boundary string) bool {
	u, e := url.Parse(raw)
	if e != nil || !validHTTPURL(raw) {
		return false
	}
	b, e := url.Parse(boundary)
	if e != nil || !validHTTPURL(boundary) || b.RawQuery != "" || b.Fragment != "" {
		return false
	}
	if !strings.EqualFold(u.Scheme, b.Scheme) || !strings.EqualFold(u.Hostname(), b.Hostname()) || effectivePort(u) != effectivePort(b) {
		return false
	}
	base := b.EscapedPath()
	path := u.EscapedPath()
	if base == "" || base == "/" {
		return true
	}
	return path == base || strings.HasPrefix(path, strings.TrimSuffix(base, "/")+"/")
}
func effectivePort(u *url.URL) string {
	if u.Port() != "" {
		return u.Port()
	}
	if strings.EqualFold(u.Scheme, "https") {
		return "443"
	}
	return "80"
}
func (a *AuthAPI) scopeViewer(c *gin.Context) bool {
	return a.allowed(c, "scope.approve") || (a.allowed(c, "target.read") && a.analyst(c))
}
func (a *AuthAPI) scopes(c *gin.Context) {
	page, limit, offset, ok := listPage(c)
	if !ok {
		return
	}
	if !validID(c, "targetID") {
		return
	}
	if !a.scopeViewer(c) {
		fail(c, 403, "FORBIDDEN", "Permission denied")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT s.id,s.scope_spec,s.activity,s.status,s.valid_from,s.valid_until,s.authorizing_party,s.authorization_ref FROM target_scopes s WHERE s.organization_id=$1 AND s.target_id=$2 ORDER BY s.valid_from DESC,s.id DESC LIMIT $3 OFFSET $4", orgID(c), c.Param("targetID"), limit, offset)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, boundary, activity, status, party, ref string
		var from, until time.Time
		if rows.Scan(&id, &boundary, &activity, &status, &from, &until, &party, &ref) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		if status == "APPROVED" && time.Now().After(until) {
			status = "EXPIRED"
		}
		out = append(out, gin.H{"id": id, "boundary_url": boundary, "activity": activity, "status": status, "valid_from": from, "valid_until": until, "authorizing_party": party, "authorization_ref": ref})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) createScope(c *gin.Context) {
	if !validID(c, "targetID") {
		return
	}
	var in struct {
		BoundaryURL, AuthorizationRef, AuthorizingParty string
		ValidFrom, ValidUntil                           time.Time
	}
	if !strictBody(c, &in, 16384) {
		return
	}
	if !validHTTPURL(in.BoundaryURL) || !validText(in.AuthorizationRef, 200) || !validText(in.AuthorizingParty, 200) || in.ValidFrom.IsZero() || !in.ValidUntil.After(in.ValidFrom) || in.ValidUntil.Sub(in.ValidFrom) > 366*24*time.Hour {
		fail(c, 400, "INVALID_INPUT", "Invalid scope")
		return
	}
	u, _ := url.Parse(in.BoundaryURL)
	if u.RawQuery != "" || u.Fragment != "" {
		fail(c, 400, "INVALID_INPUT", "Invalid scope boundary")
		return
	}
	var base, status string
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT base_url,status FROM targets WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("targetID")).Scan(&base, &status)
	if err != nil || status == "archived" {
		fail(c, 404, "NOT_FOUND", "Target not found")
		return
	}
	if !inBoundary(in.BoundaryURL, base) {
		fail(c, 400, "OUT_OF_SCOPE", "Boundary is outside target")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO target_scopes(id,organization_id,target_id,scope_spec,authorization_ref,valid_from,valid_until,authorizing_party,created_by) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8) RETURNING id", orgID(c), c.Param("targetID"), in.BoundaryURL, in.AuthorizationRef, in.ValidFrom, in.ValidUntil, in.AuthorizingParty, userID(c)).Scan(&id)
	if err != nil || auditOp(tx, orgID(c), userID(c), "scope.create", "scope", id) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}
func (a *AuthAPI) approveScope(c *gin.Context) {
	if !validID(c, "targetID") || !validID(c, "scopeID") {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var creator, party, ref, boundary, status, base string
	var from, until time.Time
	err = tx.QueryRowContext(c.Request.Context(), "SELECT s.created_by,s.authorizing_party,s.authorization_ref,s.scope_spec,s.status,s.valid_from,s.valid_until,t.base_url FROM target_scopes s JOIN targets t ON t.organization_id=s.organization_id AND t.id=s.target_id AND t.status<>'archived' WHERE s.organization_id=$1 AND s.target_id=$2 AND s.id=$3 FOR UPDATE OF s", orgID(c), c.Param("targetID"), c.Param("scopeID")).Scan(&creator, &party, &ref, &boundary, &status, &from, &until, &base)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Scope not found")
		return
	}
	if creator == userID(c) {
		fail(c, 403, "SELF_APPROVAL_DENIED", "Scope creator cannot approve")
		return
	}
	if status != "DRAFT" || time.Now().Before(from) || !time.Now().Before(until) || !validText(party, 200) || !validText(ref, 200) || !inBoundary(boundary, base) {
		fail(c, 409, "SCOPE_INVALID", "Scope cannot be approved")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE target_scopes SET status='APPROVED',approved_by=$1,approved_at=now() WHERE organization_id=$2 AND id=$3", userID(c), orgID(c), c.Param("scopeID")); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE targets SET status='authorized',version=version+1 WHERE organization_id=$1 AND id=$2 AND status='draft'", orgID(c), c.Param("targetID")); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "scope.approve", "scope", c.Param("scopeID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func (a *AuthAPI) revokeScope(c *gin.Context) {
	if !validID(c, "targetID") || !validID(c, "scopeID") {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE target_scopes SET status='REVOKED',revoked_by=$1,revoked_at=now() WHERE organization_id=$2 AND target_id=$3 AND id=$4 AND status='APPROVED'", userID(c), orgID(c), c.Param("targetID"), c.Param("scopeID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Approved scope not found")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "scope.revoke", "scope", c.Param("scopeID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func (a *AuthAPI) assessmentViewer(c *gin.Context) bool {
	return a.allowed(c, "target.read") && a.analyst(c)
}
func (a *AuthAPI) assessments(c *gin.Context) {
	page, limit, offset, ok := listPage(c)
	if !ok {
		return
	}
	if !a.assessmentViewer(c) {
		fail(c, 403, "FORBIDDEN", "Permission denied")
		return
	}
	if c.Param("targetID") != "" && !validID(c, "targetID") {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,target_id,scope_id,status,created_at FROM assessments WHERE organization_id=$1 AND ($2='' OR target_id=$2::uuid) ORDER BY created_at DESC,id DESC LIMIT $3 OFFSET $4", orgID(c), c.Param("targetID"), limit, offset)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, target, scope, status string
		var at time.Time
		if rows.Scan(&id, &target, &scope, &status, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "target_id": target, "scope_id": scope, "status": status, "created_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) assessmentHistory(c *gin.Context) {
	if !validID(c, "assessmentID") {
		return
	}
	if !a.assessmentViewer(c) {
		fail(c, 403, "FORBIDDEN", "Permission denied")
		return
	}
	var exists bool
	if a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM assessments WHERE organization_id=$1 AND id=$2)", orgID(c), c.Param("assessmentID")).Scan(&exists) != nil || !exists {
		fail(c, 404, "NOT_FOUND", "Assessment not found")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT action,occurred_at FROM audit_logs WHERE organization_id=$1 AND object_type='assessment' AND object_id=$2 ORDER BY occurred_at DESC LIMIT 100", orgID(c), c.Param("assessmentID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var action string
		var at time.Time
		if rows.Scan(&action, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"action": action, "at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
func (a *AuthAPI) createAssessment(c *gin.Context) {
	var in struct{ TargetID, ScopeID string }
	if !strictBody(c, &in, 16384) {
		return
	}
	if !uuidPattern.MatchString(in.TargetID) || !uuidPattern.MatchString(in.ScopeID) {
		fail(c, 400, "INVALID_INPUT", "Invalid assessment")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessments(id,organization_id,target_id,scope_id,status) SELECT gen_random_uuid(),s.organization_id,s.target_id,s.id,'draft' FROM target_scopes s JOIN targets t ON t.organization_id=s.organization_id AND t.id=s.target_id WHERE s.organization_id=$1 AND s.target_id=$2 AND s.id=$3 AND s.status='APPROVED' AND s.activity='offline_import' AND s.valid_from<=now() AND s.valid_until>now() AND t.status='authorized' RETURNING id", orgID(c), in.TargetID, in.ScopeID).Scan(&id)
	if err == sql.ErrNoRows {
		fail(c, 403, "SCOPE_DENIED", "Approved scope required")
		return
	}
	if err != nil || auditOp(tx, orgID(c), userID(c), "assessment.create", "assessment", id) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}
func (a *AuthAPI) assessment(c *gin.Context) {
	if !validID(c, "assessmentID") {
		return
	}
	if !a.assessmentViewer(c) {
		fail(c, 403, "FORBIDDEN", "Permission denied")
		return
	}
	var target, scope, status string
	var at time.Time
	if a.db.QueryRowContext(c.Request.Context(), "SELECT target_id,scope_id,status,created_at FROM assessments WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("assessmentID")).Scan(&target, &scope, &status, &at) != nil {
		fail(c, 404, "NOT_FOUND", "Assessment not found")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": c.Param("assessmentID"), "target_id": target, "scope_id": scope, "status": status, "created_at": at}})
}
func (a *AuthAPI) assessmentRuns(c *gin.Context) {
	if !validID(c, "assessmentID") {
		return
	}
	if !a.assessmentViewer(c) {
		fail(c, 403, "FORBIDDEN", "Permission denied")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,status,source_tool,source_version,started_at,finished_at FROM assessment_runs WHERE organization_id=$1 AND assessment_id=$2 ORDER BY started_at DESC LIMIT 100", orgID(c), c.Param("assessmentID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, status, source string
		var version sql.NullString
		var start, finish sql.NullTime
		if rows.Scan(&id, &status, &source, &version, &start, &finish) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "status": status, "source_tool": source, "source_version": version.String, "started_at": start.Time, "finished_at": finish.Time})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
func (a *AuthAPI) cancelAssessment(c *gin.Context) {
	if !validID(c, "assessmentID") {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE assessments SET status='cancelled' WHERE organization_id=$1 AND id=$2 AND status='draft'", orgID(c), c.Param("assessmentID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 409, "INVALID_TRANSITION", "Assessment not draft")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "assessment.cancel", "assessment", c.Param("assessmentID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
