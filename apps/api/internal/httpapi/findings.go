package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (a *AuthAPI) visibleFinding(c *gin.Context, id string) bool {
	var ok bool
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM findings f WHERE f.organization_id=$1 AND f.id=$2 AND ($4 OR EXISTS(SELECT 1 FROM remediation_tasks rt WHERE rt.organization_id=f.organization_id AND rt.finding_id=f.id AND rt.assignee_id=$3)))", orgID(c), id, userID(c), a.analyst(c)).Scan(&ok)
	return err == nil && ok
}
func redactedContext(raw string) string {
	var x struct{ Method, Location, URL string }
	if json.Unmarshal([]byte(raw), &x) != nil {
		return ""
	}
	u, e := url.Parse(x.URL)
	if e != nil {
		return ""
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	return x.Method + " " + u.String()
}
func (a *AuthAPI) findings(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 || page > 10000 || limit < 1 || limit > 100 {
		fail(c, 400, "INVALID_PAGE", "Invalid pagination")
		return
	}
	status := c.Query("status")
	severity := c.Query("severity")
	search := strings.TrimSpace(c.Query("q"))
	if len(search) > 200 || len(status) > 40 || len(severity) > 40 {
		fail(c, 400, "INVALID_FILTER", "Invalid filter")
		return
	}
	if status != "" && !map[string]bool{"open": true, "prioritized": true, "assigned": true, "in_remediation": true, "pending_verification": true, "verified": true, "closed": true, "reopened": true}[status] {
		fail(c, 400, "INVALID_FILTER", "Invalid status")
		return
	}
	if severity != "" && !map[string]bool{"critical": true, "high": true, "medium": true, "low": true, "informational": true, "unknown": true}[severity] {
		fail(c, 400, "INVALID_FILTER", "Invalid severity")
		return
	}
	order := map[string]string{"last_seen_desc": "f.last_seen_at DESC,f.id DESC", "last_seen_asc": "f.last_seen_at ASC,f.id ASC", "title_asc": "f.title ASC,f.id ASC", "title_desc": "f.title DESC,f.id DESC"}[c.DefaultQuery("sort", "last_seen_desc")]
	if order == "" {
		fail(c, 400, "INVALID_SORT", "Invalid sort")
		return
	}
	sqlText := "SELECT f.id,f.target_id,f.title,f.status,f.severity,f.last_seen_at FROM findings f WHERE f.organization_id=$1 AND ($3 OR EXISTS(SELECT 1 FROM remediation_tasks rt WHERE rt.organization_id=f.organization_id AND rt.finding_id=f.id AND rt.assignee_id=$2)) AND ($4='' OR f.status=$4) AND ($5='' OR f.severity=$5) AND ($6='' OR f.title ILIKE '%'||$6||'%') ORDER BY " + order + " LIMIT $7 OFFSET $8"
	rows, err := a.db.QueryContext(c.Request.Context(), sqlText, orgID(c), userID(c), a.analyst(c), status, severity, search, limit, (page-1)*limit)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, target, title, st string
		var sev sql.NullString
		var at time.Time
		if rows.Scan(&id, &target, &title, &st, &sev, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		out = append(out, gin.H{"id": id, "target_id": target, "title": title, "status": st, "severity": sev.String, "last_seen_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "page": page, "limit": limit})
}
func (a *AuthAPI) finding(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	id := c.Param("findingID")
	if !a.visibleFinding(c, id) {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	var target, definition, title, context, status string
	var severity sql.NullString
	var first, last time.Time
	var version int
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT target_id,vulnerability_definition_id,title,affected_endpoint,status,severity,first_seen_at,last_seen_at,version FROM findings WHERE organization_id=$1 AND id=$2", orgID(c), id).Scan(&target, &definition, &title, &context, &status, &severity, &first, &last, &version)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	refs := []gin.H{}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT reference_type,reference_value FROM vulnerability_references WHERE organization_id=$1 AND finding_id=$2 ORDER BY reference_type,reference_value LIMIT 100", orgID(c), id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var kind, value string
		if rows.Scan(&kind, &value) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		refs = append(refs, gin.H{"type": kind, "value": value})
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": id, "target_id": target, "definition_id": definition, "title": title, "resource": redactedContext(context), "status": status, "severity": severity.String, "references": refs, "first_seen_at": first, "last_seen_at": last, "version": version, "risk": nil, "priority": nil}})
}
func (a *AuthAPI) occurrences(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	id := c.Param("findingID")
	if !a.visibleFinding(c, id) {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	broad := a.analyst(c)
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT o.id,o.result_id,o.observed_at,o.source_tool,o.source_vulnerability_id,o.source_endpoint,o.source_method,o.source_location,o.original_severity,o.original_description,o.original_cvss,o.source_evidence FROM finding_occurrences o WHERE o.organization_id=$1 AND o.finding_id=$2 ORDER BY o.observed_at DESC LIMIT 100", orgID(c), id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var oid, result string
		var at time.Time
		var source, sourceID, endpoint, method, location, severity, description, cvss, evidence sql.NullString
		if rows.Scan(&oid, &result, &at, &source, &sourceID, &endpoint, &method, &location, &severity, &description, &cvss, &evidence) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": oid, "result_id": result, "observed_at": at, "source_tool": source.String, "source_vulnerability_id": sourceID.String, "original_severity": severity.String}
		if broad {
			item["source_endpoint"] = endpoint.String
			item["method"] = method.String
			item["location"] = location.String
			item["original_description"] = description.String
			item["original_cvss"] = cvss.String
			item["source_evidence"] = evidence.String
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
func (a *AuthAPI) findingHistory(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	id := c.Param("findingID")
	if !a.visibleFinding(c, id) {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	statusRows, err := a.db.QueryContext(c.Request.Context(), "SELECT from_status,to_status,reason,created_at FROM finding_status_history WHERE organization_id=$1 AND finding_id=$2 ORDER BY created_at DESC LIMIT 100", orgID(c), id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer statusRows.Close()
	statuses := []gin.H{}
	for statusRows.Next() {
		var from, reason sql.NullString
		var to string
		var at time.Time
		if statusRows.Scan(&from, &to, &reason, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		statuses = append(statuses, gin.H{"from": from.String, "to": to, "reason": reason.String, "at": at})
	}
	annotationRows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,note,description,created_at FROM finding_annotations WHERE organization_id=$1 AND finding_id=$2 ORDER BY created_at DESC LIMIT 100", orgID(c), id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer annotationRows.Close()
	annotations := []gin.H{}
	for annotationRows.Next() {
		var aid string
		var note, description sql.NullString
		var at time.Time
		if annotationRows.Scan(&aid, &note, &description, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": aid, "at": at}
		if a.analyst(c) {
			item["note"] = note.String
			item["description"] = description.String
		}
		annotations = append(annotations, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"statuses": statuses, "annotations": annotations}})
}
func (a *AuthAPI) annotateFinding(c *gin.Context) {
	if !validID(c, "findingID") {
		return
	}
	var in struct{ Note, Description *string }
	if !strictBody(c, &in, 16384) {
		return
	}
	if (in.Note == nil && in.Description == nil) || (in.Note != nil && !validText(*in.Note, 4000)) || (in.Description != nil && !validText(*in.Description, 8000)) {
		fail(c, 400, "INVALID_INPUT", "Invalid analyst annotation")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO finding_annotations(organization_id,finding_id,actor_id,note,description) SELECT $1,id,$3,$4,$5 FROM findings WHERE organization_id=$1 AND id=$2 RETURNING id", orgID(c), c.Param("findingID"), userID(c), in.Note, in.Description).Scan(&id)
	if err == sql.ErrNoRows {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	if err != nil || auditOp(tx, orgID(c), userID(c), "finding.annotate", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id}})
}
