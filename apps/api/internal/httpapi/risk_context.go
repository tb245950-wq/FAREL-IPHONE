package httpapi

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"vulnsight/api/internal/riskcalc"
)

func findingAccess(a *AuthAPI, c *gin.Context) bool {
	if !validID(c, "findingID") {
		return false
	}
	if !a.visibleFinding(c, c.Param("findingID")) {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return false
	}
	return true
}

func (a *AuthAPI) assetContext(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	if !a.visibleAsset(c, c.Param("assetID")) {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	var criticality sql.NullInt64
	var exposure string
	if a.db.QueryRowContext(c.Request.Context(), "SELECT criticality,exposure FROM assets WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("assetID")).Scan(&criticality, &exposure) != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	var value any
	if criticality.Valid {
		value = criticality.Int64
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"criticality": value, "exposure": exposure}})
}

func (a *AuthAPI) assetContextHistory(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	if !a.visibleAsset(c, c.Param("assetID")) {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,actor_id,previous_criticality,criticality,previous_exposure,exposure,justification,information_source,changed_at FROM asset_context_history WHERE organization_id=$1 AND asset_id=$2 ORDER BY changed_at DESC,id DESC LIMIT 100", orgID(c), c.Param("assetID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, actor, oldExposure, exposure, reason, source string
		var old, newValue sql.NullInt64
		var at time.Time
		if rows.Scan(&id, &actor, &old, &newValue, &oldExposure, &exposure, &reason, &source, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": id, "previous_criticality": nil, "criticality": nil, "previous_exposure": oldExposure, "exposure": exposure, "changed_at": at}
		if old.Valid {
			item["previous_criticality"] = old.Int64
		}
		if newValue.Valid {
			item["criticality"] = newValue.Int64
		}
		if a.analyst(c) {
			item["actor_id"] = actor
			item["justification"] = reason
			item["information_source"] = source
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}

func (a *AuthAPI) updateAssetContext(c *gin.Context) {
	if !validID(c, "assetID") {
		return
	}
	var in struct {
		Criticality   *int   `json:"criticality"`
		Exposure      string `json:"exposure"`
		Justification string `json:"justification"`
		Source        string `json:"source"`
	}
	if !strictBody(c, &in, 16384) {
		return
	}
	if (in.Criticality != nil && (*in.Criticality < 1 || *in.Criticality > 5)) || !map[string]bool{"INTERNET": true, "INTERNAL": true, "ISOLATED": true, "UNKNOWN": true}[in.Exposure] || !validText(in.Justification, 1000) || !validText(in.Source, 500) {
		fail(c, 400, "INVALID_CONTEXT", "Invalid asset context")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var previous sql.NullInt64
	var oldExposure, status string
	if err = tx.QueryRowContext(c.Request.Context(), "SELECT criticality,exposure,status FROM assets WHERE organization_id=$1 AND id=$2 FOR UPDATE", orgID(c), c.Param("assetID")).Scan(&previous, &oldExposure, &status); err != nil {
		fail(c, 404, "NOT_FOUND", "Asset not found")
		return
	}
	if status == "archived" {
		fail(c, 409, "ARCHIVED", "Archived asset")
		return
	}
	if _, err = tx.ExecContext(c.Request.Context(), "UPDATE assets SET criticality=$3,exposure=$4 WHERE organization_id=$1 AND id=$2", orgID(c), c.Param("assetID"), in.Criticality, in.Exposure); err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	var old any
	if previous.Valid {
		old = previous.Int64
	}
	_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO asset_context_history(organization_id,asset_id,actor_id,previous_criticality,criticality,previous_exposure,exposure,justification,information_source) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)", orgID(c), c.Param("assetID"), userID(c), old, in.Criticality, oldExposure, in.Exposure, strings.TrimSpace(in.Justification), strings.TrimSpace(in.Source))
	if err != nil || auditOp(tx, orgID(c), userID(c), "asset.context.update", "asset", c.Param("assetID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"criticality": in.Criticality, "exposure": in.Exposure}})
}

func (a *AuthAPI) contextEvidence(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,kind,state,source,reference,observed_at,verified_at,cvss_version,cvss_vector,cvss_score,vector_verified FROM finding_context_evidence WHERE organization_id=$1 AND finding_id=$2 ORDER BY created_at DESC,id DESC LIMIT 100", orgID(c), c.Param("findingID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, kind, source, ref string
		var state, version, vector sql.NullString
		var score sql.NullFloat64
		var observed, verified time.Time
		var checked bool
		if rows.Scan(&id, &kind, &state, &source, &ref, &observed, &verified, &version, &vector, &score, &checked) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": id, "kind": kind, "state": state.String, "verified_at": verified, "cvss_version": version.String, "cvss_score": nil, "vector_verified": checked}
		if score.Valid {
			item["cvss_score"] = score.Float64
		}
		if a.analyst(c) {
			item["source"] = source
			item["reference"] = ref
			item["observed_at"] = observed
			item["cvss_vector"] = vector.String
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}

func (a *AuthAPI) addContextEvidence(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct {
		Kind        string    `json:"kind"`
		State       string    `json:"state"`
		Source      string    `json:"source"`
		Reference   string    `json:"reference"`
		ObservedAt  time.Time `json:"observedAt"`
		VerifiedAt  time.Time `json:"verifiedAt"`
		CVSSVersion string    `json:"cvssVersion"`
		CVSSVector  string    `json:"cvssVector"`
		CVSSScore   *float64  `json:"cvssScore"`
	}
	if !strictBody(c, &in, 16384) {
		return
	}
	if !validText(in.Source, 100) || !validText(in.Reference, 500) || in.ObservedAt.IsZero() || in.VerifiedAt.IsZero() || in.ObservedAt.After(in.VerifiedAt) || in.VerifiedAt.After(time.Now()) {
		fail(c, 400, "INVALID_EVIDENCE", "Invalid evidence provenance")
		return
	}
	var score any
	var vector any
	var version any
	var state any
	verified := false
	switch in.Kind {
	case "CVSS":
		if in.State != "" || len(in.CVSSVector) > 300 {
			fail(c, 400, "INVALID_CVSS", "Invalid CVSS evidence")
			return
		}
		value, ok, err := riskcalc.ValidateCVSS(in.CVSSVersion, in.CVSSVector, in.CVSSScore)
		if err != nil {
			fail(c, 400, "INVALID_CVSS", "Invalid CVSS vector or score")
			return
		}
		score = value
		version = in.CVSSVersion
		verified = ok
		if in.CVSSVector != "" {
			vector = in.CVSSVector
		}
	case "EXPLOITABILITY":
		if !map[string]bool{"CONFIRMED": true, "NOT_OBSERVED": true, "UNKNOWN": true}[in.State] || !map[string]bool{"CISA_KEV": true, "VENDOR_ADVISORY": true, "SECURITY_RESEARCH": true, "AUTHORIZED_ASSESSMENT": true}[in.Source] || (in.State == "NOT_OBSERVED" && in.Source == "CISA_KEV") || in.CVSSVersion != "" || in.CVSSVector != "" || in.CVSSScore != nil {
			fail(c, 400, "INVALID_EVIDENCE", "Invalid exploitability evidence")
			return
		}
		state = in.State
	case "THREAT":
		if !map[string]bool{"ACTIVE": true, "NOT_OBSERVED": true, "UNKNOWN": true}[in.State] || !map[string]bool{"CISA_KEV": true, "VENDOR_ADVISORY": true, "THREAT_REPORT": true}[in.Source] || (in.State == "NOT_OBSERVED" && in.Source == "CISA_KEV") || in.CVSSVersion != "" || in.CVSSVector != "" || in.CVSSScore != nil {
			fail(c, 400, "INVALID_EVIDENCE", "Invalid threat evidence")
			return
		}
		state = in.State
	default:
		fail(c, 400, "INVALID_EVIDENCE", "Invalid evidence kind")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO finding_context_evidence(organization_id,finding_id,actor_id,kind,state,source,reference,observed_at,verified_at,cvss_version,cvss_vector,cvss_score,vector_verified) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id", orgID(c), c.Param("findingID"), userID(c), in.Kind, state, in.Source, in.Reference, in.ObservedAt, in.VerifiedAt, version, vector, score, verified).Scan(&id)
	if err != nil || auditOp(tx, orgID(c), userID(c), "finding.context.update", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(http.StatusCreated, gin.H{"status": "ok", "data": gin.H{"id": id, "vector_verified": verified}})
}

func (a *AuthAPI) addAnalystSeverity(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct {
		Severity      string `json:"severity"`
		Justification string `json:"justification"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !map[string]bool{"INFO": true, "LOW": true, "MEDIUM": true, "HIGH": true, "CRITICAL": true}[in.Severity] || !validText(in.Justification, 1000) {
		fail(c, 400, "INVALID_SEVERITY", "Invalid analyst severity")
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO finding_analyst_severity(organization_id,finding_id,actor_id,severity,justification) VALUES($1,$2,$3,$4,$5) RETURNING id", orgID(c), c.Param("findingID"), userID(c), in.Severity, strings.TrimSpace(in.Justification)).Scan(&id)
	if err != nil || auditOp(tx, orgID(c), userID(c), "finding.severity.update", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id, "severity": in.Severity}})
}

func (a *AuthAPI) analystSeverity(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,severity,justification,actor_id,created_at FROM finding_analyst_severity WHERE organization_id=$1 AND finding_id=$2 ORDER BY created_at DESC,id DESC LIMIT 100", orgID(c), c.Param("findingID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, sev, reason, actor string
		var at time.Time
		if rows.Scan(&id, &sev, &reason, &actor, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": id, "severity": sev, "at": at}
		if a.analyst(c) {
			item["justification"] = reason
			item["actor_id"] = actor
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
