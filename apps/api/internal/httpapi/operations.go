package httpapi

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *AuthAPI) registerOperations(g *gin.RouterGroup) {
	g.GET("/remediation-tasks", a.require("remediation.read"), a.tasks)
	g.POST("/remediation-tasks", a.require("remediation.assign"), a.createTask)
	g.GET("/remediation-tasks/:taskID", a.require("remediation.read"), a.task)
	g.GET("/remediation-tasks/:taskID/history", a.require("remediation.read"), a.taskHistory)
	g.POST("/remediation-tasks/:taskID/reassign", a.require("remediation.assign"), a.reassignTask)
	g.POST("/remediation-tasks/:taskID/progress", a.require("remediation.progress.update"), a.progressTask)
	g.POST("/remediation-tasks/:taskID/verification/start", a.require("verification.decide"), a.startVerification)
	g.POST("/remediation-tasks/:taskID/notes", a.require("remediation.note.add"), a.taskNote)
	g.GET("/remediation-tasks/:taskID/notes", a.require("remediation.read"), a.taskNotes)
	g.GET("/remediation-tasks/:taskID/evidence", a.require("remediation.read"), a.taskEvidence)
	g.POST("/remediation-tasks/:taskID/evidence", a.require("remediation.evidence.add"), a.uploadEvidence)
	g.GET("/remediation-tasks/:taskID/evidence/:evidenceID/download", a.require("remediation.evidence.read"), a.downloadEvidence)
	g.POST("/reassessments", a.require("reassessment.create"), a.createReassessment)
	g.GET("/reassessments/:runID", a.require("reassessment.read"), a.reassessment)
	g.POST("/remediation-tasks/:taskID/verification", a.require("verification.decide"), a.verifyTask)
	g.GET("/remediation-tasks/:taskID/verifications", a.require("remediation.read"), a.taskVerifications)
	g.POST("/findings/:findingID/close", a.require("finding.close"), a.closeFinding)
	g.POST("/findings/:findingID/reopen", a.require("finding.reopen"), a.reopenFinding)
	g.GET("/assets", a.require("target.read"), a.assets)
	g.POST("/assets", a.require("target.create"), a.createAsset)
	g.GET("/assets/:assetID", a.require("target.read"), a.asset)
	g.PATCH("/assets/:assetID", a.require("target.update"), a.updateAsset)
	g.POST("/assets/:assetID/archive", a.require("target.archive"), a.archiveAsset)
	g.GET("/assets/:assetID/context", a.require("target.read"), a.assetContext)
	g.GET("/assets/:assetID/context/history", a.require("target.read"), a.assetContextHistory)
	g.PATCH("/assets/:assetID/context", a.require("asset.context.update"), a.updateAssetContext)
	g.GET("/targets", a.require("target.read"), a.targets)
	g.POST("/targets", a.require("target.create"), a.createTarget)
	g.GET("/targets/:targetID", a.require("target.read"), a.target)
	g.GET("/targets/:targetID/assessments", a.assessments)
	g.PATCH("/targets/:targetID", a.require("target.update"), a.updateTarget)
	g.POST("/targets/:targetID/archive", a.require("target.archive"), a.archiveTarget)
	g.GET("/targets/:targetID/scopes", a.scopes)
	g.POST("/targets/:targetID/scopes", a.require("target.create"), a.createScope)
	g.POST("/targets/:targetID/scopes/:scopeID/approve", a.require("scope.approve"), a.approveScope)
	g.POST("/targets/:targetID/scopes/:scopeID/revoke", a.require("scope.revoke"), a.revokeScope)
	g.GET("/assessments", a.assessments)
	g.POST("/assessments", a.require("assessment.create"), a.createAssessment)
	g.GET("/assessments/:assessmentID", a.assessment)
	g.GET("/assessments/:assessmentID/runs", a.assessmentRuns)
	g.GET("/assessments/:assessmentID/history", a.assessmentHistory)
	g.POST("/assessments/:assessmentID/cancel", a.require("assessment.create"), a.cancelAssessment)
	g.POST("/assessments/:assessmentID/import", a.require("assessment.import"), a.importAssessment)
	g.GET("/findings", a.require("finding.read"), a.findings)
	g.GET("/findings/:findingID", a.require("finding.read"), a.finding)
	g.GET("/findings/:findingID/occurrences", a.require("finding.read"), a.occurrences)
	g.GET("/findings/:findingID/history", a.require("finding.history.read"), a.findingHistory)
	g.PATCH("/findings/:findingID/analysis", a.require("finding.update"), a.annotateFinding)
	g.GET("/findings/:findingID/context-evidence", a.require("finding.read"), a.contextEvidence)
	g.POST("/findings/:findingID/context-evidence", a.require("finding.context.update"), a.addContextEvidence)
	g.GET("/findings/:findingID/analyst-severity", a.require("finding.read"), a.analystSeverity)
	g.POST("/findings/:findingID/analyst-severity", a.require("finding.severity.update"), a.addAnalystSeverity)
	g.POST("/findings/:findingID/risk-assessments", a.require("risk.assess"), a.assessRisk)
	g.GET("/findings/:findingID/risk-assessments", a.require("finding.history.read"), a.riskHistory)
	g.GET("/findings/:findingID/risk-assessments/current", a.require("finding.read"), a.currentRisk)
	g.GET("/findings/:findingID/risk-assessments/:riskID/factors", a.require("finding.history.read"), a.riskFactors)
	g.GET("/findings/:findingID/predictions", a.require("prediction.read"), a.predictions)
	g.POST("/findings/:findingID/predictions/request", a.require("prediction.request"), a.requestPrediction)
	g.GET("/findings/:findingID/priority-decisions", a.require("finding.history.read"), a.priorityHistory)
	g.POST("/findings/:findingID/priority-decisions/manual", a.require("priority.manual"), a.manualPriority)
	g.POST("/findings/:findingID/priority-decisions/accept", a.require("priority.accept"), a.acceptPriority)
	g.POST("/findings/:findingID/priority-decisions/override", a.require("priority.override"), a.overridePriority)
}

func strictBody(c *gin.Context, value any, limit int64) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if d.Decode(value) != nil || d.Decode(new(any)) != io.EOF {
		fail(c, 400, "INVALID_INPUT", "Invalid request")
		return false
	}
	return true
}
func validText(s string, max int) bool { return len(strings.TrimSpace(s)) > 0 && len(s) <= max }
func listPage(c *gin.Context) (int, int, int, bool) {
	page, e1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, e2 := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if e1 != nil || e2 != nil || page < 1 || page > 10000 || limit < 1 || limit > 100 {
		fail(c, 400, "INVALID_PAGE", "Invalid pagination")
		return 0, 0, 0, false
	}
	return page, limit, (page - 1) * limit, true
}
func validID(c *gin.Context, key string) bool {
	if uuidPattern.MatchString(c.Param(key)) {
		return true
	}
	fail(c, 404, "NOT_FOUND", "Resource not found")
	return false
}
func (a *AuthAPI) allowed(c *gin.Context, permission string) bool {
	var ok bool
	return a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM member_roles mr JOIN roles r ON r.id=mr.role_id AND r.status='ACTIVE' JOIN role_permissions rp ON rp.role_id=r.id JOIN permissions p ON p.id=rp.permission_id WHERE mr.organization_id=$1 AND mr.user_id=$2 AND p.name=$3 AND (r.system_defined OR r.organization_id=mr.organization_id))", orgID(c), userID(c), permission).Scan(&ok) == nil && ok
}
func (a *AuthAPI) analyst(c *gin.Context) bool {
	var ok bool
	return a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM member_roles mr JOIN roles r ON r.id=mr.role_id AND r.system_defined AND r.name='Security Analyst' AND r.status='ACTIVE' WHERE mr.organization_id=$1 AND mr.user_id=$2)", orgID(c), userID(c)).Scan(&ok) == nil && ok
}
func auditOp(tx *sql.Tx, org, actor, action, objectType, objectID string) error {
	_, err := tx.Exec("INSERT INTO audit_logs(id,organization_id,actor_id,action,object_type,object_id,outcome) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,'success')", org, actor, action, objectType, objectID)
	return err
}
func (a *AuthAPI) visibleAsset(c *gin.Context, id string) bool {
	var ok bool
	broad := a.analyst(c)
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM assets a WHERE a.organization_id=$1 AND a.id=$2 AND ($4 OR EXISTS(SELECT 1 FROM targets t JOIN findings f ON f.organization_id=t.organization_id AND f.target_id=t.id JOIN remediation_tasks rt ON rt.organization_id=f.organization_id AND rt.finding_id=f.id WHERE t.organization_id=a.organization_id AND t.asset_id=a.id AND rt.assignee_id=$3)))", orgID(c), id, userID(c), broad).Scan(&ok)
	return err == nil && ok
}
func (a *AuthAPI) visibleTarget(c *gin.Context, id string) bool {
	var ok bool
	broad := a.analyst(c)
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM targets t WHERE t.organization_id=$1 AND t.id=$2 AND ($4 OR EXISTS(SELECT 1 FROM findings f JOIN remediation_tasks rt ON rt.organization_id=f.organization_id AND rt.finding_id=f.id WHERE f.organization_id=t.organization_id AND f.target_id=t.id AND rt.assignee_id=$3)))", orgID(c), id, userID(c), broad).Scan(&ok)
	return err == nil && ok
}
func (a *AuthAPI) assets(c *gin.Context) {
	page, limit, offset, ok := listPage(c)
	if !ok {
		return
	}
	broad := a.analyst(c)
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT a.id,a.name,a.kind,a.status FROM assets a WHERE a.organization_id=$1 AND ($3 OR EXISTS(SELECT 1 FROM targets t JOIN findings f ON f.organization_id=t.organization_id AND f.target_id=t.id JOIN remediation_tasks rt ON rt.organization_id=f.organization_id AND rt.finding_id=f.id WHERE t.organization_id=a.organization_id AND t.asset_id=a.id AND rt.assignee_id=$2)) ORDER BY a.created_at DESC,a.id DESC LIMIT $4 OFFSET $5", orgID(c), userID(c), broad, limit, offset)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, name, kind, status string
		if rows.Scan(&id, &name, &kind, &status) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "name": name, "kind": kind, "status": status})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) createAsset(c *gin.Context) {
	var in struct{ Name, Kind string }
	if !strictBody(c, &in, 16384) {
		return
	}
	if !validText(in.Name, 200) || !validText(in.Kind, 80) {
		fail(c, 400, "INVALID_INPUT", "Invalid asset")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assets(id,organization_id,name,kind) VALUES(gen_random_uuid(),$1,$2,$3) RETURNING id", orgID(c), strings.TrimSpace(in.Name), strings.TrimSpace(in.Kind)).Scan(&id)
	if err != nil || auditOp(tx, orgID(c), userID(c), "asset.create", "asset", id) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}
func (a *AuthAPI) asset(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	id := c.Param("assetID")
	if !a.visibleAsset(c, id) {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	var name, kind, status string
	var at time.Time
	if a.db.QueryRowContext(c.Request.Context(), "SELECT name,kind,status,created_at FROM assets WHERE organization_id=$1 AND id=$2", orgID(c), id).Scan(&name, &kind, &status, &at) != nil {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": id, "name": name, "kind": kind, "status": status, "created_at": at}})
}
func (a *AuthAPI) updateAsset(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	var in struct{ Name, Kind *string }
	if !strictBody(c, &in, 16384) {
		return
	}
	if (in.Name == nil && in.Kind == nil) || (in.Name != nil && !validText(*in.Name, 200)) || (in.Kind != nil && !validText(*in.Kind, 80)) {
		fail(c, 400, "INVALID_INPUT", "Invalid asset update")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE assets SET name=COALESCE($1,name),kind=COALESCE($2,kind) WHERE organization_id=$3 AND id=$4 AND status='active'", in.Name, in.Kind, orgID(c), c.Param("assetID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "asset.update", "asset", c.Param("assetID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func (a *AuthAPI) archiveAsset(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var dependent bool
	err = tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM targets WHERE organization_id=$1 AND asset_id=$2 AND status<>'archived')", orgID(c), c.Param("assetID")).Scan(&dependent)
	if err != nil || dependent {
		fail(c, 409, "ASSET_IN_USE", "Archive targets first")
		return
	}
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE assets SET status='archived' WHERE organization_id=$1 AND id=$2 AND status='active'", orgID(c), c.Param("assetID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "asset.archive", "asset", c.Param("assetID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func validHTTPURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")) && u.Hostname() != "" && u.User == nil && len(raw) <= 2048
}
func validBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	return validHTTPURL(raw) && err == nil && u.RawQuery == "" && u.Fragment == ""
}
func (a *AuthAPI) targets(c *gin.Context) {
	page, limit, offset, ok := listPage(c)
	if !ok {
		return
	}
	broad := a.analyst(c)
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT t.id,t.asset_id,t.name,t.status,t.version FROM targets t WHERE t.organization_id=$1 AND ($3 OR EXISTS(SELECT 1 FROM findings f JOIN remediation_tasks rt ON rt.organization_id=f.organization_id AND rt.finding_id=f.id WHERE f.organization_id=t.organization_id AND f.target_id=t.id AND rt.assignee_id=$2)) ORDER BY t.created_at DESC,t.id DESC LIMIT $4 OFFSET $5", orgID(c), userID(c), broad, limit, offset)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, asset, name, status string
		var version int
		if rows.Scan(&id, &asset, &name, &status, &version) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "asset_id": asset, "name": name, "status": status, "version": version})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) createTarget(c *gin.Context) {
	var in struct{ AssetID, Name, BaseURL string }
	if !strictBody(c, &in, 16384) {
		return
	}
	if !uuidPattern.MatchString(in.AssetID) || !validText(in.Name, 200) || !validBaseURL(in.BaseURL) {
		fail(c, 400, "INVALID_INPUT", "Invalid target")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO targets(id,organization_id,asset_id,name,base_url,status) SELECT gen_random_uuid(),$1,id,$3,$4,'draft' FROM assets WHERE organization_id=$1 AND id=$2 AND status='active' RETURNING id", orgID(c), in.AssetID, strings.TrimSpace(in.Name), in.BaseURL).Scan(&id)
	if err == sql.ErrNoRows {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	if err != nil || auditOp(tx, orgID(c), userID(c), "target.create", "target", id) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}
func (a *AuthAPI) target(c *gin.Context) {
	if !validID(c, "targetID") {
		return
	}
	id := c.Param("targetID")
	if !a.visibleTarget(c, id) {
		fail(c, 404, "NOT_FOUND", "Target not found")
		return
	}
	var asset, name, base, status string
	var version int
	if a.db.QueryRowContext(c.Request.Context(), "SELECT asset_id,name,base_url,status,version FROM targets WHERE organization_id=$1 AND id=$2", orgID(c), id).Scan(&asset, &name, &base, &status, &version) != nil {
		fail(c, 404, "NOT_FOUND", "Target not found")
		return
	}
	if !a.analyst(c) {
		u, _ := url.Parse(base)
		u.RawQuery = ""
		u.Fragment = ""
		base = u.String()
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": id, "asset_id": asset, "name": name, "base_url": base, "status": status, "version": version}})
}
func (a *AuthAPI) updateTarget(c *gin.Context) {
	if !validID(c, "targetID") {
		return
	}
	var in struct {
		Name, BaseURL *string
		Version       int
	}
	if !strictBody(c, &in, 16384) {
		return
	}
	if in.Version < 1 || (in.Name == nil && in.BaseURL == nil) || (in.Name != nil && !validText(*in.Name, 200)) || (in.BaseURL != nil && !validBaseURL(*in.BaseURL)) {
		fail(c, 400, "INVALID_INPUT", "Invalid target update")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	if in.BaseURL != nil {
		var active bool
		if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM target_scopes WHERE organization_id=$1 AND target_id=$2 AND status='APPROVED' AND valid_until>now())", orgID(c), c.Param("targetID")).Scan(&active) != nil || active {
			fail(c, 409, "SCOPE_ACTIVE", "Revoke scope first")
			return
		}
	}
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE targets SET name=COALESCE($1,name),base_url=COALESCE($2,base_url),version=version+1 WHERE organization_id=$3 AND id=$4 AND version=$5 AND status<>'archived'", in.Name, in.BaseURL, orgID(c), c.Param("targetID"), in.Version)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 409, "VERSION_CONFLICT", "Target changed or unavailable")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "target.update", "target", c.Param("targetID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
func (a *AuthAPI) archiveTarget(c *gin.Context) {
	if !validID(c, "targetID") {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var active bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM target_scopes WHERE organization_id=$1 AND target_id=$2 AND status='APPROVED' AND valid_until>now())", orgID(c), c.Param("targetID")).Scan(&active) != nil || active {
		fail(c, 409, "SCOPE_ACTIVE", "Revoke scope first")
		return
	}
	result, err := tx.ExecContext(c.Request.Context(), "UPDATE targets SET status='archived',version=version+1 WHERE organization_id=$1 AND id=$2 AND status<>'archived'", orgID(c), c.Param("targetID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		fail(c, 404, "NOT_FOUND", "Target not found")
		return
	}
	if auditOp(tx, orgID(c), userID(c), "target.archive", "target", c.Param("targetID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok"})
}
