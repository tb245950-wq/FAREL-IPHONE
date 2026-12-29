package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

var taskLabels = map[string]string{"open": "ASSIGNED", "in_progress": "IN_PROGRESS", "submitted": "SUBMITTED", "under_verification": "UNDER_VERIFICATION", "done": "VERIFIED", "reopened": "REWORK_REQUIRED"}

func (a *AuthAPI) taskVisible(c *gin.Context, taskID string) bool {
	if !validID(c, "taskID") {
		return false
	}
	var ok bool
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM remediation_tasks t WHERE t.organization_id=$1 AND t.id=$2 AND ($4 OR t.assignee_id=$3))", orgID(c), taskID, userID(c), a.analyst(c)).Scan(&ok)
	if err != nil || !ok {
		fail(c, 404, "NOT_FOUND", "Task not found")
		return false
	}
	return true
}
func activeDeveloper(tx *sql.Tx, org, assignee string) bool {
	var ok bool
	return tx.QueryRow("SELECT EXISTS(SELECT 1 FROM organization_members m JOIN member_roles mr ON mr.organization_id=m.organization_id AND mr.user_id=m.user_id JOIN roles r ON r.id=mr.role_id AND r.system_defined AND r.name='Developer' AND r.status='ACTIVE' WHERE m.organization_id=$1 AND m.user_id=$2 AND m.active)", org, assignee).Scan(&ok) == nil && ok
}
func (a *AuthAPI) createTask(c *gin.Context) {
	var in struct {
		FindingID  string     `json:"findingID"`
		AssigneeID string     `json:"assigneeID"`
		Reason     string     `json:"reason"`
		DueAt      *time.Time `json:"dueAt"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !uuidPattern.MatchString(in.FindingID) || !uuidPattern.MatchString(in.AssigneeID) || !validText(in.Reason, 1000) {
		fail(c, 400, "INVALID_INPUT", "Finding, assignee and reason required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var findingStatus string
	if tx.QueryRowContext(c.Request.Context(), "SELECT status FROM findings WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), in.FindingID).Scan(&findingStatus) != nil {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	if findingStatus == "closed" || !activeDeveloper(tx, orgID(c), in.AssigneeID) {
		fail(c, 409, "INVALID_ASSIGNMENT", "Finding or assignee unavailable")
		return
	}
	var decision bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM priority_decisions WHERE organization_id=$1 AND finding_id=$2 AND priority IN ('P1','P2','P3','P4'))", orgID(c), in.FindingID).Scan(&decision) != nil || !decision {
		fail(c, 409, "PRIORITY_REQUIRED", "Analyst priority decision required")
		return
	}
	var id string
	e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO remediation_tasks(id,organization_id,finding_id,assignee_id,status,due_at) VALUES(gen_random_uuid(),$1,$2,$3,'open',$4) RETURNING id", orgID(c), in.FindingID, in.AssigneeID, in.DueAt).Scan(&id)
	if e == nil {
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_events(organization_id,task_id,actor_id,event_type,to_status,new_assignee,reason) VALUES($1,$2,$3,'ASSIGNED','ASSIGNED',$4,$5)", orgID(c), id, userID(c), in.AssigneeID, strings.TrimSpace(in.Reason))
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "remediation.assign", "remediation_task", id)
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id, "state": "ASSIGNED"}})
}
func (a *AuthAPI) tasks(c *gin.Context) {
	page, limit, offset, ok := listPage(c)
	if !ok {
		return
	}
	state := c.Query("state")
	physical := ""
	if state != "" {
		for key, label := range taskLabels {
			if label == state {
				physical = key
			}
		}
		if physical == "" {
			fail(c, 400, "INVALID_FILTER", "Invalid state")
			return
		}
	}
	finding := c.Query("findingID")
	if finding != "" && !uuidPattern.MatchString(finding) {
		fail(c, 400, "INVALID_FILTER", "Invalid finding")
		return
	}
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT id,finding_id,assignee_id,status,version,created_at FROM remediation_tasks WHERE organization_id=$1 AND ($3 OR assignee_id=$2) AND ($4='' OR status=$4) AND ($5='' OR finding_id=$5::uuid) ORDER BY created_at DESC,id DESC LIMIT $6 OFFSET $7", orgID(c), userID(c), a.analyst(c), physical, finding, limit, offset)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, f, assignee, state string
		var version int
		var at time.Time
		if rows.Scan(&id, &f, &assignee, &state, &version, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "finding_id": f, "assignee_id": assignee, "state": taskLabels[state], "version": version, "created_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) task(c *gin.Context) {
	if !a.taskVisible(c, c.Param("taskID")) {
		return
	}
	var f, assignee, state string
	var version int
	var due sql.NullTime
	var at time.Time
	if a.db.QueryRowContext(c.Request.Context(), "SELECT finding_id,assignee_id,status,version,due_at,created_at FROM remediation_tasks WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("taskID")).Scan(&f, &assignee, &state, &version, &due, &at) != nil {
		fail(c, 404, "NOT_FOUND", "Task not found")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": c.Param("taskID"), "finding_id": f, "assignee_id": assignee, "state": taskLabels[state], "version": version, "due_at": due, "created_at": at}})
}
func (a *AuthAPI) taskHistory(c *gin.Context) {
	if !a.taskVisible(c, c.Param("taskID")) {
		return
	}
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT event_type,from_status,to_status,previous_assignee,new_assignee,reason,actor_id,created_at FROM remediation_task_events WHERE organization_id=$1 AND task_id=$2 ORDER BY created_at,id LIMIT 200", orgID(c), c.Param("taskID"))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var kind, reason, actor string
		var from, to, prev, next sql.NullString
		var at time.Time
		if rows.Scan(&kind, &from, &to, &prev, &next, &reason, &actor, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"event": kind, "from": from, "to": to, "previous_assignee": prev, "new_assignee": next, "reason": reason, "actor_id": actor, "created_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
func (a *AuthAPI) reassignTask(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	var in struct {
		AssigneeID string `json:"assigneeID"`
		Reason     string `json:"reason"`
		Version    int    `json:"version"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !uuidPattern.MatchString(in.AssigneeID) || !validText(in.Reason, 1000) || in.Version < 1 {
		fail(c, 400, "INVALID_INPUT", "Assignee, reason and version required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var old, state string
	var version int
	if tx.QueryRowContext(c.Request.Context(), "SELECT assignee_id,status,version FROM remediation_tasks WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("taskID")).Scan(&old, &state, &version) != nil {
		fail(c, 404, "NOT_FOUND", "Task not found")
		return
	}
	if version != in.Version || state == "submitted" || state == "under_verification" || state == "done" || old == in.AssigneeID || !activeDeveloper(tx, orgID(c), in.AssigneeID) {
		fail(c, 409, "INVALID_REASSIGNMENT", "Task cannot be reassigned")
		return
	}
	_, e = tx.ExecContext(c.Request.Context(), "UPDATE remediation_tasks SET assignee_id=$1,version=version+1 WHERE organization_id=$2 AND id=$3", in.AssigneeID, orgID(c), c.Param("taskID"))
	if e == nil {
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_events(organization_id,task_id,actor_id,event_type,from_status,to_status,previous_assignee,new_assignee,reason) VALUES($1,$2,$3,'REASSIGNED',$4,$4,$5,$6,$7)", orgID(c), c.Param("taskID"), userID(c), taskLabels[state], old, in.AssigneeID, strings.TrimSpace(in.Reason))
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "remediation.reassign", "remediation_task", c.Param("taskID"))
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"version": version + 1}})
}
func (a *AuthAPI) progressTask(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	var in struct {
		State   string `json:"state"`
		Version int    `json:"version"`
		Reason  string `json:"reason"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if in.Version < 1 || !validText(in.Reason, 1000) {
		fail(c, 400, "INVALID_INPUT", "Version and reason required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var old, assignee string
	var version int
	if tx.QueryRowContext(c.Request.Context(), "SELECT status,assignee_id,version FROM remediation_tasks WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("taskID")).Scan(&old, &assignee, &version) != nil || assignee != userID(c) {
		fail(c, 404, "NOT_FOUND", "Assigned task not found")
		return
	}
	next := ""
	if (old == "open" || old == "reopened") && in.State == "IN_PROGRESS" {
		next = "in_progress"
	}
	if old == "in_progress" && in.State == "SUBMITTED" {
		next = "submitted"
	}
	if next == "" || version != in.Version {
		fail(c, 409, "INVALID_TRANSITION", "Task transition or version invalid")
		return
	}
	_, e = tx.ExecContext(c.Request.Context(), "UPDATE remediation_tasks SET status=$1,version=version+1 WHERE organization_id=$2 AND id=$3", next, orgID(c), c.Param("taskID"))
	if e == nil && next == "submitted" {
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_submissions(organization_id,task_id,submitted_by) VALUES($1,$2,$3)", orgID(c), c.Param("taskID"), userID(c))
	}
	if e == nil {
		_, e = tx.ExecContext(c.Request.Context(), "INSERT INTO remediation_task_events(organization_id,task_id,actor_id,event_type,from_status,to_status,reason) VALUES($1,$2,$3,'STATUS',$4,$5,$6)", orgID(c), c.Param("taskID"), userID(c), taskLabels[old], in.State, strings.TrimSpace(in.Reason))
	}
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "remediation.progress", "remediation_task", c.Param("taskID"))
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "data": gin.H{"state": in.State, "version": version + 1}})
}
func (a *AuthAPI) taskNote(c *gin.Context) {
	if !validID(c, "taskID") {
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !validText(in.Note, 4000) {
		fail(c, 400, "INVALID_INPUT", "Note required")
		return
	}
	tx, e := a.db.BeginTx(c.Request.Context(), nil)
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var ok bool
	if tx.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM remediation_tasks WHERE organization_id=$1 AND id=$2 AND assignee_id=$3)", orgID(c), c.Param("taskID"), userID(c)).Scan(&ok) != nil || !ok {
		fail(c, 404, "NOT_FOUND", "Assigned task not found")
		return
	}
	var id string
	e = tx.QueryRowContext(c.Request.Context(), "INSERT INTO remediation_updates(id,organization_id,task_id,author_id,note) VALUES(gen_random_uuid(),$1,$2,$3,$4) RETURNING id", orgID(c), c.Param("taskID"), userID(c), strings.TrimSpace(in.Note)).Scan(&id)
	if e == nil {
		e = auditOp(tx, orgID(c), userID(c), "remediation.note", "remediation_task", c.Param("taskID"))
	}
	if e != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}

func (a *AuthAPI) taskNotes(c *gin.Context) {
	if !a.taskVisible(c, c.Param("taskID")) {
		return
	}
	rows, e := a.db.QueryContext(c.Request.Context(), "SELECT id,note,author_id,created_at FROM remediation_updates WHERE organization_id=$1 AND task_id=$2 ORDER BY created_at DESC,id DESC LIMIT 200", orgID(c), c.Param("taskID"))
	if e != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, note, actor string
		var at time.Time
		if rows.Scan(&id, &note, &actor, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "note": note, "author_id": actor, "created_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
