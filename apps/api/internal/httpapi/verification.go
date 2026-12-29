package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *AuthAPI) verifyTask(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	var in struct {
		RunID         string `json:"runID"`
		Outcome       string `json:"outcome"`
		Justification string `json:"justification"`
		Version       int    `json:"version"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !uuidPattern.MatchString(in.RunID) || !validText(in.Justification, 2000) || in.Version < 1 || (in.Outcome != "PASSED" && in.Outcome != "FAILED" && in.Outcome != "INSUFFICIENT_EVIDENCE") {
		fail(c, 400, "INVALID_VERIFICATION", "Run, outcome, reason and version required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var finding, target, assignee, state, submission string
	var version int
	var submittedAt time.Time
	e = tx.QueryRowContext(c.Request.Context(), "SELECT t.finding_id,f.target_id,t.assignee_id,t.status,t.version,s.id,s.submitted_at FROM remediation_tasks t JOIN findings f ON f.organization_id=t.organization_id AND f.id=t.finding_id JOIN LATERAL (SELECT id,submitted_at FROM remediation_submissions WHERE organization_id=t.organization_id AND task_id=t.id ORDER BY submitted_at DESC,id DESC LIMIT 1) s ON true WHERE t.organization_id=$1 AND t.id=$2 FOR UPDATE OF t,f", orgID(c), c.Param("taskID")).Scan(&finding, &target, &assignee, &state, &version, &submission, &submittedAt)
	if e != nil {
		fail(c, 404, "NOT_FOUND", "Task or submission not found")
		return
	}
	if state != "under_verification" || version != in.Version || assignee == userID(c) || workedOnTask(tx, orgID(c), c.Param("taskID"), userID(c)) {
		fail(c, 409, "INVALID_VERIFICATION", "Verifier or task state invalid")
		return
	}
	var observation, result, observed, ref, digest string
	var started, finished time.Time
	e = tx.QueryRowContext(c.Request.Context(), "SELECT o.id,o.result_id,o.observed_state,o.evidence_ref,o.evidence_digest,r.started_at,r.finished_at FROM reassessment_observations o JOIN assessment_runs r ON r.organization_id=o.organization_id AND r.id=o.run_id AND r.run_kind='reassessment' AND r.status='succeeded' JOIN assessments a ON a.organization_id=r.organization_id AND a.id=r.assessment_id JOIN target_scopes s ON s.organization_id=a.organization_id AND s.id=a.scope_id AND s.status='APPROVED' AND s.activity='offline_import' WHERE o.organization_id=$1 AND o.task_id=$2 AND o.run_id=$3 AND o.submission_id=$4 AND o.finding_id=$5 AND o.target_id=$6 AND r.started_at>s.valid_from AND r.finished_at<=s.valid_until", orgID(c), c.Param("taskID"), in.RunID, submission, finding, target).Scan(&observation, &result, &observed, &ref, &digest, &started, &finished)
	if e != nil || !started.After(submittedAt) || finished.After(time.Now()) {
		fail(c, 409, "INSUFFICIENT_COVERAGE", "Current submission lacks valid reassessment coverage")
		return
	}
	if (in.Outcome == "PASSED" && observed != "REMEDIATED") || (in.Outcome == "FAILED" && observed != "PERSISTENT") || (in.Outcome == "INSUFFICIENT_EVIDENCE" && observed != "INCONCLUSIVE") {
		fail(c, 409, "OUTCOME_CONFLICT", "Outcome contradicts assessment evidence")
		return
	}
	if in.Outcome == "PASSED" {
		var newer bool
		if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM finding_occurrences WHERE organization_id=$1 AND finding_id=$2 AND observed_at>$3)", orgID(c), finding, finished).Scan(&newer) != nil || newer {
			fail(c, 409, "CONTRADICTORY_OCCURRENCE", "Newer finding occurrence blocks successful verification")
			return
		}
	}
	outcome := map[string]string{"PASSED": "passed", "FAILED": "failed", "INSUFFICIENT_EVIDENCE": "inconclusive"}[in.Outcome]
	var id string
	e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO verifications(id,organization_id,finding_id,target_id,task_id,run_id,result_id,evidence_ref,evidence_digest,verified_by,outcome,rationale,submission_id,observation_id) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id", orgID(c), finding, target, c.Param("taskID"), in.RunID, result, ref, digest, userID(c), outcome, strings.TrimSpace(in.Justification), submission, observation).Scan(&id)
	next := ""
	if in.Outcome == "PASSED" {
		next = "done"
	}
	if in.Outcome == "FAILED" {
		next = "reopened"
	}
	if e == nil && next != "" {
		_, e = tx.ExecContext(c.Request.Context(), "UPDATE remediation_tasks SET status=$1,version=version+1 WHERE organization_id=$2 AND id=$3", next, orgID(c), c.Param("taskID"))
		if e == nil {
			_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_events(organization_id,task_id,actor_id,event_type,from_status,to_status,reason) VALUES($1,$2,$3,'STATUS','UNDER_VERIFICATION',$4,$5)", orgID(c), c.Param("taskID"), userID(c), taskLabels[next], strings.TrimSpace(in.Justification))
		}
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "verification."+strings.ToLower(in.Outcome), "verification", id)
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	stateOut := "UNDER_VERIFICATION"
	newVersion := version
	if next != "" {
		stateOut = taskLabels[next]
		newVersion++
	}
	c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": gin.H{"id": id, "outcome": in.Outcome, "state": stateOut, "version": newVersion}})
}
func (a *AuthAPI) taskVerifications(c *gin.Context) {
	if !a.taskVisible(c, c.Param("taskID")) {
		return
	}
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT id,run_id,outcome,rationale,verified_by,verified_at FROM verifications WHERE organization_id=$1 AND task_id=$2 ORDER BY verified_at DESC,id DESC LIMIT 100", orgID(c), c.Param("taskID"))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, run, outcome, reason, actor string
		var at time.Time
		if rows.Scan(&id, &run, &outcome, &reason, &actor, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "run_id": run, "outcome": strings.ToUpper(outcome), "justification": reason, "verified_by": actor, "verified_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}

func writeFindingStatus(tx *sql.Tx, org, finding, actor, from, to, reason string) error {
	if _, e := tx.Exec("UPDATE findings SET status=$1,version=version+1 WHERE organization_id=$2 AND id=$3", to, org, finding); e != nil {
		return e
	}
	_, e := tx.Exec("INSERT INTO finding_status_history(id,organization_id,finding_id,actor_id,from_status,to_status,reason) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6)", org, finding, actor, from, to, reason)
	return e
}

func (a *AuthAPI) closeFinding(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	var in struct {
		Justification string `json:"justification"`
		Version       int    `json:"version"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !validText(in.Justification, 2000) || in.Version < 1 {
		fail(c, 400, "INVALID_INPUT", "Justification and version required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var current string
	var version int
	var lastSeen time.Time
	if tx.QueryRowContext(c.Request.Context(), "SELECT status,version,last_seen_at FROM findings WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("findingID")).Scan(&current, &version, &lastSeen) != nil {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	if current == "closed" || version != in.Version {
		fail(c, 409, "INVALID_TRANSITION", "Finding state or version invalid")
		return
	}
	rows, e := tx.QueryContext(c.Request.Context(), "SELECT id,status FROM remediation_tasks WHERE organization_id=$1 AND finding_id=$2 ORDER BY id FOR UPDATE", orgID(c), c.Param("findingID"))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	type item struct{ id, status string }
	tasks := []item{}
	for rows.Next() {
		var x item
		if rows.Scan(&x.id, &x.status) != nil {
			rows.Close()
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		tasks = append(tasks, x)
	}
	rows.Close()
	reasons := []gin.H{}
	var latestPass time.Time
	if len(tasks) == 0 {
		reasons = append(reasons, gin.H{"code": "NO_TASKS"})
	}
	for _, task := range tasks {
		if task.status != "done" {
			reasons = append(reasons, gin.H{"task_id": task.id, "code": "TASK_NOT_VERIFIED"})
			continue
		}
		var submission string
		var submittedAt time.Time
		if tx.QueryRowContext(c.Request.Context(), "SELECT id,submitted_at FROM remediation_submissions WHERE organization_id=$1 AND task_id=$2 ORDER BY submitted_at DESC,id DESC LIMIT 1", orgID(c), task.id).Scan(&submission, &submittedAt) != nil {
			reasons = append(reasons, gin.H{"task_id": task.id, "code": "NO_SUBMISSION"})
			continue
		}
		var outcome string
		var verifiedAt, finished time.Time
		var observed string
		e = tx.QueryRowContext(c.Request.Context(), "SELECT v.outcome,v.verified_at,r.finished_at,o.observed_state FROM verifications v JOIN reassessment_observations o ON o.id=v.observation_id AND o.organization_id=v.organization_id AND o.submission_id=v.submission_id JOIN assessment_runs r ON r.organization_id=v.organization_id AND r.id=v.run_id WHERE v.organization_id=$1 AND v.task_id=$2 AND v.submission_id=$3 ORDER BY v.verified_at DESC,v.id DESC LIMIT 1", orgID(c), task.id, submission).Scan(&outcome, &verifiedAt, &finished, &observed)
		if e != nil || outcome != "passed" || observed != "REMEDIATED" || !finished.After(submittedAt) {
			reasons = append(reasons, gin.H{"task_id": task.id, "code": "LATEST_VERIFICATION_INVALID"})
			continue
		}
		if verifiedAt.After(latestPass) {
			latestPass = verifiedAt
		}
	}
	var newer bool
	if len(tasks) > 0 && (latestPass.IsZero() || lastSeen.After(latestPass) || tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM finding_occurrences WHERE organization_id=$1 AND finding_id=$2 AND observed_at>$3)", orgID(c), c.Param("findingID"), latestPass).Scan(&newer) != nil || newer) {
		reasons = append(reasons, gin.H{"code": "NEWER_OCCURRENCE"})
	}
	if len(reasons) > 0 {
		c.JSON(409, gin.H{"status": "error", "error": gin.H{"code": "CLOSURE_DENIED", "message": "Closure conditions not met", "reasons": reasons}})
		return
	}
	reason := strings.TrimSpace(in.Justification)
	from := current
	for _, next := range []string{"pending_verification", "verified", "closed"} {
		if current == next {
			continue
		}
		if e = writeFindingStatus(tx, orgID(c), c.Param("findingID"), userID(c), from, next, reason); e != nil {
			fail(c, 409, "CLOSURE_DENIED", "Closure transition rejected")
			return
		}
		from = next
	}
	if auditOp(tx, orgID(c), userID(c), "finding.close", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"state": "CLOSED"}})
}

func (a *AuthAPI) reopenFinding(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	var in struct {
		Justification string `json:"justification"`
		Version       int    `json:"version"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !validText(in.Justification, 2000) || in.Version < 1 {
		fail(c, 400, "INVALID_INPUT", "Justification and version required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var state string
	var version int
	if tx.QueryRowContext(c.Request.Context(), "SELECT status,version FROM findings WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("findingID")).Scan(&state, &version) != nil {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	if state != "closed" || version != in.Version {
		fail(c, 409, "INVALID_TRANSITION", "Only closed finding can be reopened")
		return
	}
	var evidence bool
	e = tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM finding_occurrences o WHERE o.organization_id=$1 AND o.finding_id=$2 AND o.observed_at>(SELECT max(created_at) FROM finding_status_history WHERE organization_id=$1 AND finding_id=$2 AND to_status='closed'))", orgID(c), c.Param("findingID")).Scan(&evidence)
	if e != nil || !evidence {
		fail(c, 409, "RECURRENCE_REQUIRED", "New same-identity occurrence required")
		return
	}
	if writeFindingStatus(tx, orgID(c), c.Param("findingID"), userID(c), "closed", "reopened", strings.TrimSpace(in.Justification)) != nil || auditOp(tx, orgID(c), userID(c), "finding.reopen", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"state": "REOPENED"}})
}
