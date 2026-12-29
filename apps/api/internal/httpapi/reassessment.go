package httpapi

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type coverageInput struct {
	TaskID               string `json:"taskID"`
	Endpoint             string `json:"endpoint"`
	Method               string `json:"method"`
	VulnerabilityContext string `json:"vulnerabilityContext"`
	Procedure            string `json:"procedure"`
	ObservedState        string `json:"observedState"`
	EvidenceRef          string `json:"evidenceRef"`
	EvidenceDigest       string `json:"evidenceDigest"`
	Limitations          string `json:"limitations"`
}

func (a *AuthAPI) createReassessment(c *gin.Context) {
	var in struct {
		TargetID      string          `json:"targetID"`
		FindingID     string          `json:"findingID"`
		ScopeID       string          `json:"scopeID"`
		SourceTool    string          `json:"sourceTool"`
		SourceVersion string          `json:"sourceVersion"`
		StartedAt     time.Time       `json:"startedAt"`
		FinishedAt    time.Time       `json:"finishedAt"`
		ArtifactRef   string          `json:"artifactRef"`
		ReportFormat  string          `json:"reportFormat"`
		Report        string          `json:"report"`
		Coverage      []coverageInput `json:"coverage"`
	}
	if !strictBody(c, &in, 2<<20) {
		return
	}
	if !uuidPattern.MatchString(in.TargetID) || !uuidPattern.MatchString(in.FindingID) || !uuidPattern.MatchString(in.ScopeID) || !validText(in.ArtifactRef, 500) || len(in.Coverage) == 0 || len(in.Coverage) > 50 || in.StartedAt.IsZero() || in.FinishedAt.Before(in.StartedAt) || in.FinishedAt.After(time.Now().Add(5*time.Minute)) {
		fail(c, 400, "INVALID_REASSESSMENT", "Invalid reassessment scope or time")
		return
	}
	if in.SourceTool != "MANUAL" && in.SourceTool != "nuclei" && in.SourceTool != "zap" {
		fail(c, 400, "INVALID_REASSESSMENT", "Unsupported source")
		return
	}
	var records []importItem
	if in.SourceTool == "MANUAL" {
		if in.Report != "" || in.ReportFormat != "" {
			fail(c, 400, "INVALID_REASSESSMENT", "Manual procedure cannot include scanner report")
			return
		}
	} else {
		expected := "nuclei-jsonl"
		if in.SourceTool == "zap" {
			expected = "zap-traditional-json"
		}
		if in.ReportFormat != expected || in.Report == "" {
			fail(c, 400, "INVALID_REASSESSMENT", "Supported report required")
			return
		}
		var e error
		records, e = parseReport(in.ReportFormat, []byte(in.Report))
		if e != nil {
			fail(c, 400, "INVALID_FORMAT", "Malformed report")
			return
		}
	}
	for _, v := range in.Coverage {
		if !uuidPattern.MatchString(v.TaskID) || !validHTTPURL(v.Endpoint) || !validMethod(v.Method) || !validText(v.VulnerabilityContext, 300) || !validText(v.Procedure, 2000) || !validText(v.EvidenceRef, 500) || len(v.EvidenceDigest) != 64 || len(v.Limitations) > 1000 || (v.ObservedState != "REMEDIATED" && v.ObservedState != "PERSISTENT" && v.ObservedState != "INCONCLUSIVE") {
			fail(c, 400, "INVALID_COVERAGE", "Invalid task coverage")
			return
		}
		if _, e := hex.DecodeString(v.EvidenceDigest); e != nil {
			fail(c, 400, "INVALID_COVERAGE", "Invalid evidence digest")
			return
		}
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var boundary, scopeStatus, activity, targetStatus, namespace, identifier, affected string
	var validFrom, validUntil time.Time
	e = tx.QueryRowContext(c.Request.Context(), "SELECT s.scope_spec,s.status,s.activity,s.valid_from,s.valid_until,t.status,d.namespace,d.identifier,f.affected_endpoint FROM target_scopes s JOIN targets t ON t.organization_id=s.organization_id AND t.id=s.target_id JOIN findings f ON f.organization_id=t.organization_id AND f.target_id=t.id JOIN vulnerability_definitions d ON d.organization_id=f.organization_id AND d.id=f.vulnerability_definition_id WHERE s.organization_id=$1 AND s.id=$2 AND s.target_id=$3 AND f.id=$4 FOR UPDATE OF s,f", orgID(c), in.ScopeID, in.TargetID, in.FindingID).Scan(&boundary, &scopeStatus, &activity, &validFrom, &validUntil, &targetStatus, &namespace, &identifier, &affected)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "Scope or finding not found")
		return
	}
	if scopeStatus != "APPROVED" || activity != "offline_import" || targetStatus != "authorized" || in.StartedAt.Before(validFrom) || in.FinishedAt.After(validUntil) || time.Now().Before(validFrom) || !time.Now().Before(validUntil) {
		fail(c, 403, "SCOPE_DENIED", "Approved current scope required")
		return
	}
	if in.SourceTool != "MANUAL" && in.SourceTool != namespace {
		fail(c, 409, "INVALID_FINDING", "Scanner source does not match finding")
		return
	}
	var original struct {
		URL    string `json:"url"`
		Method string `json:"method"`
	}
	if json.Unmarshal([]byte(affected), &original) != nil || original.URL == "" {
		fail(c, 409, "INVALID_FINDING", "Finding context unavailable")
		return
	}
	for _, item := range records {
		if item.Observed.Before(in.StartedAt) || item.Observed.After(in.FinishedAt) || !inBoundary(item.URL, boundary) || item.Source != in.SourceTool || item.Identifier != identifier || item.Context != affected {
			fail(c, 403, "OUT_OF_SCOPE", "Report contains unrelated record")
			return
		}
	}
	seen := map[string]bool{}
	submissions := map[string]string{}
	for _, v := range in.Coverage {
		if seen[v.TaskID] || !inBoundary(v.Endpoint, boundary) || v.VulnerabilityContext != identifier || canonicalOrEmpty(v.Endpoint) != original.URL || v.Method != original.Method {
			fail(c, 409, "INVALID_COVERAGE", "Coverage does not match finding or scope")
			return
		}
		seen[v.TaskID] = true
		var status, subID string
		var submittedAt time.Time
		e = tx.QueryRowContext(c.Request.Context(), "SELECT t.status,s.id,s.submitted_at FROM remediation_tasks t JOIN LATERAL (SELECT id,submitted_at FROM remediation_submissions WHERE organization_id=t.organization_id AND task_id=t.id ORDER BY submitted_at DESC,id DESC LIMIT 1) s ON true WHERE t.organization_id=$1 AND t.id=$2 AND t.finding_id=$3 FOR UPDATE OF t", orgID(c), v.TaskID, in.FindingID).Scan(&status, &subID, &submittedAt)
		if e != nil || !(status == "submitted" || status == "under_verification") || !in.StartedAt.After(submittedAt) {
			fail(c, 409, "INVALID_COVERAGE", "Latest submitted work must precede reassessment")
			return
		}
		submissions[v.TaskID] = subID
		if len(records) > 0 && v.ObservedState == "REMEDIATED" {
			fail(c, 409, "CONTRADICTORY_RESULT", "Report still detects the finding")
			return
		}
	}
	var assessmentID, runID, resultID string
	e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessments(id,organization_id,target_id,scope_id,status) VALUES(gen_random_uuid(),$1,$2,$3,'completed') RETURNING id", orgID(c), in.TargetID, in.ScopeID).Scan(&assessmentID)
	if e == nil {
		e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessment_runs(id,organization_id,assessment_id,target_id,run_kind,status,source_tool,source_version,started_at,finished_at) VALUES(gen_random_uuid(),$1,$2,$3,'reassessment','succeeded',$4,$5,$6,$7) RETURNING id", orgID(c), assessmentID, in.TargetID, in.SourceTool, in.SourceVersion, in.StartedAt, in.FinishedAt).Scan(&runID)
	}
	raw := in.Report
	if raw == "" {
		raw = in.ArtifactRef + in.StartedAt.Format(time.RFC3339Nano)
	}
	sum := sha256.Sum256([]byte(raw))
	digest := hex.EncodeToString(sum[:])
	if e == nil {
		e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO assessment_results(id,organization_id,run_id,target_id,artifact_ref,content_digest,parser_version) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,'reassessment-v1') RETURNING id", orgID(c), runID, in.TargetID, in.ArtifactRef, digest).Scan(&resultID)
	}
	for _, item := range records {
		if e != nil {
			break
		}
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO finding_occurrences(id,organization_id,finding_id,target_id,result_id,source_record_key,observed_at,evidence_ref,source_tool,source_vulnerability_id,source_endpoint,source_method,source_location,original_severity,original_description,original_cvss,source_evidence) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)", orgID(c), in.FindingID, in.TargetID, resultID, item.RecordKey, item.Observed, in.ArtifactRef, item.Source, item.Identifier, item.URL, item.Method, item.Location, item.OriginalSeverity, item.Description, item.CVSS, item.Evidence)
	}
	if e == nil && len(records) > 0 {
		_, e = tx.ExecContext(c.Request.Context(), "UPDATE findings SET last_seen_at=greatest(last_seen_at,$1),version=version+1 WHERE organization_id=$2 AND id=$3", in.FinishedAt, orgID(c), in.FindingID)
	}
	for _, v := range in.Coverage {
		if e != nil {
			break
		}
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_assessment_runs(organization_id,task_id,run_id,finding_id,target_id,coverage_note,submission_id) VALUES($1,$2,$3,$4,$5,$6,$7)", orgID(c), v.TaskID, runID, in.FindingID, in.TargetID, strings.TrimSpace(v.Procedure), submissions[v.TaskID])
		if e == nil {
			_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO reassessment_observations(organization_id,task_id,run_id,finding_id,target_id,submission_id,result_id,observed_state,endpoint,method,vulnerability_context,procedure,evidence_ref,evidence_digest,limitations,recorded_by) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)", orgID(c), v.TaskID, runID, in.FindingID, in.TargetID, submissions[v.TaskID], resultID, v.ObservedState, v.Endpoint, v.Method, v.VulnerabilityContext, strings.TrimSpace(v.Procedure), v.EvidenceRef, v.EvidenceDigest, v.Limitations, userID(c))
		}
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "reassessment.create", "assessment_run", runID)
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": gin.H{"id": runID, "assessment_id": assessmentID, "result_id": resultID, "covered_tasks": len(in.Coverage)}})
}
func canonicalOrEmpty(raw string) string { x, _ := canonicalURL(raw); return x }

func (a *AuthAPI) reassessment(c *gin.Context) {
	if !validID(c, "runID") {
		return
	}
	var target, finding, source, status string
	var start, end time.Time
	e := a.db.QueryRowContext(c.Request.Context(), "SELECT r.target_id,o.finding_id,r.source_tool,r.status,r.started_at,r.finished_at FROM assessment_runs r JOIN reassessment_observations o ON o.organization_id=r.organization_id AND o.run_id=r.id WHERE r.organization_id=$1 AND r.id=$2 AND ($4 OR EXISTS(SELECT 1 FROM remediation_tasks t WHERE t.organization_id=o.organization_id AND t.id=o.task_id AND t.assignee_id=$3)) LIMIT 1", orgID(c), c.Param("runID"), userID(c), a.analyst(c)).Scan(&target, &finding, &source, &status, &start, &end)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "Reassessment not found")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": c.Param("runID"), "target_id": target, "finding_id": finding, "source": source, "run_status": status, "started_at": start, "finished_at": end}})
}

func (a *AuthAPI) startVerification(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	var in struct {
		Version int    `json:"version"`
		Reason  string `json:"reason"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if in.Version < 1 || !validText(in.Reason, 1000) {
		fail(c, 400, "INVALID_INPUT", "Reason and version required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var status, assignee string
	var version int
	if tx.QueryRowContext(c.Request.Context(), "SELECT status,assignee_id,version FROM remediation_tasks WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("taskID")).Scan(&status, &assignee, &version) != nil {
		fail(c, 404, "NOT_FOUND", "Task not found")
		return
	}
	if status != "submitted" || version != in.Version || assignee == userID(c) || workedOnTask(tx, orgID(c), c.Param("taskID"), userID(c)) {
		fail(c, 409, "INVALID_TRANSITION", "Submission or verifier invalid")
		return
	}
	_, e = tx.ExecContext(c.Request.Context(), "UPDATE remediation_tasks SET status='under_verification',version=version+1 WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("taskID"))
	if e == nil {
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_events(organization_id,task_id,actor_id,event_type,from_status,to_status,reason) VALUES($1,$2,$3,'STATUS','SUBMITTED','UNDER_VERIFICATION',$4)", orgID(c), c.Param("taskID"), userID(c), strings.TrimSpace(in.Reason))
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "verification.start", "remediation_task", c.Param("taskID"))
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"state": "UNDER_VERIFICATION", "version": version + 1}})
}
func workedOnTask(tx *sql.Tx, org, task, actor string) bool {
	var worked bool
	return tx.QueryRow("SELECT EXISTS(SELECT 1 FROM remediation_submissions WHERE organization_id=$1 AND task_id=$2 AND submitted_by=$3 UNION SELECT 1 FROM remediation_updates WHERE organization_id=$1 AND task_id=$2 AND author_id=$3 UNION SELECT 1 FROM remediation_task_events WHERE organization_id=$1 AND task_id=$2 AND actor_id=$3 AND event_type='STATUS' AND to_status IN ('IN_PROGRESS','SUBMITTED'))", org, task, actor).Scan(&worked) == nil && worked
}
