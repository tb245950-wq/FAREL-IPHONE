package httpapi

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"vulnsight/api/internal/riskcalc"
)

type riskEvidence struct {
	ID, State, Source, Reference, Version, Vector string
	Score                                         sql.NullFloat64
	Verified                                      time.Time
	Found                                         bool
}

func latestRiskEvidence(tx *sql.Tx, org, finding, kind string) (riskEvidence, error) {
	var x riskEvidence
	var state, version, vector sql.NullString
	err := tx.QueryRow("SELECT id,state,source,reference,verified_at,cvss_version,cvss_vector,cvss_score FROM finding_context_evidence WHERE organization_id=$1 AND finding_id=$2 AND kind=$3 ORDER BY verified_at DESC,created_at DESC,id DESC LIMIT 1", org, finding, kind).Scan(&x.ID, &state, &x.Source, &x.Reference, &x.Verified, &version, &vector, &x.Score)
	if err == sql.ErrNoRows {
		return x, nil
	}
	if err != nil {
		return x, err
	}
	x.State = state.String
	x.Version = version.String
	x.Vector = vector.String
	x.Found = true
	return x, nil
}

func (a *AuthAPI) assessRisk(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct{}
	if !strictBody(c, &in, 4096) {
		return
	}
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var criticality sql.NullInt64
	var exposure string
	err = tx.QueryRowContext(c.Request.Context(), "SELECT a.criticality,a.exposure FROM findings f JOIN targets t ON t.organization_id=f.organization_id AND t.id=f.target_id JOIN assets a ON a.organization_id=t.organization_id AND a.id=t.asset_id WHERE f.organization_id=$1 AND f.id=$2", orgID(c), c.Param("findingID")).Scan(&criticality, &exposure)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Finding not found")
		return
	}
	var assetContextID sql.NullString
	_ = tx.QueryRowContext(c.Request.Context(), "SELECT h.id FROM findings f JOIN targets t ON t.organization_id=f.organization_id AND t.id=f.target_id JOIN asset_context_history h ON h.organization_id=t.organization_id AND h.asset_id=t.asset_id WHERE f.organization_id=$1 AND f.id=$2 ORDER BY h.changed_at DESC,h.id DESC LIMIT 1", orgID(c), c.Param("findingID")).Scan(&assetContextID)
	data := map[string]riskEvidence{}
	for _, kind := range []string{"CVSS", "EXPLOITABILITY", "THREAT"} {
		x, e := latestRiskEvidence(tx, orgID(c), c.Param("findingID"), kind)
		if e != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		data[kind] = x
	}
	now := time.Now().UTC()
	var inputs riskcalc.Inputs
	if criticality.Valid {
		n := int(criticality.Int64)
		inputs.Criticality = &n
	}
	inputs.Exposure = exposure
	if x := data["CVSS"]; x.Found && x.Score.Valid && x.Version != "" && x.Source != "" && x.Reference != "" {
		n := int(x.Score.Float64*10 + 0.5)
		inputs.CVSS = &n
	}
	if x := data["EXPLOITABILITY"]; x.Found && riskcalc.Fresh(x.Verified, now, 30) {
		inputs.Exploitability = x.State
	}
	if x := data["THREAT"]; x.Found && riskcalc.Fresh(x.Verified, now, 7) {
		inputs.Threat = x.State
	}
	r := riskcalc.Calculate(inputs)
	reasons := []string{}
	for _, key := range r.Missing {
		switch key {
		case "EXPLOITABILITY":
			if x := data[key]; x.Found && !riskcalc.Fresh(x.Verified, now, 30) {
				reasons = append(reasons, "EXPLOITABILITY_EXPIRED")
			} else {
				reasons = append(reasons, "EXPLOITABILITY_UNKNOWN")
			}
		case "THREAT":
			if x := data[key]; x.Found && !riskcalc.Fresh(x.Verified, now, 7) {
				reasons = append(reasons, "THREAT_EXPIRED")
			} else {
				reasons = append(reasons, "THREAT_UNKNOWN")
			}
		default:
			reasons = append(reasons, key+"_MISSING")
		}
	}
	snapshot := map[string]any{"methodology": riskcalc.Methodology, "criticality": inputs.Criticality, "exposure": exposure, "asset_context_history_id": assetContextID, "cvss": data["CVSS"], "exploitability": data["EXPLOITABILITY"], "threat": data["THREAT"], "normalized": r.Normalized, "weights": r.Weights, "contributions_cents": r.Contributions, "missing_reasons": reasons}
	snapJSON, _ := json.Marshal(snapshot)
	reasonsJSON, _ := json.Marshal(reasons)
	var score, class, cvssScore, cvssVersion, cvssVector any
	if r.ScoreCents != nil {
		score = float64(*r.ScoreCents) / 100
		class = r.Class
	}
	if x := data["CVSS"]; inputs.CVSS != nil {
		cvssScore = x.Score.Float64
		cvssVersion = x.Version
		if x.Vector != "" {
			cvssVector = x.Vector
		}
	}
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO risk_assessments(id,organization_id,finding_id,assessed_by,cvss_version,cvss_vector,cvss_score,methodology_version,calculation_status,risk_score,risk_class,missing_reasons,input_snapshot) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id", orgID(c), c.Param("findingID"), userID(c), cvssVersion, cvssVector, cvssScore, riskcalc.Methodology, r.Status, score, class, reasonsJSON, snapJSON).Scan(&id)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	for _, key := range []string{"CVSS", "CRITICALITY", "EXPOSURE", "EXPLOITABILITY", "THREAT"} {
		var normalized, weight, contribution, evidenceID, observed any
		if val, ok := r.Normalized[key]; ok {
			normalized = float64(val) / 10
		}
		weight = float64(r.Weights[key]) / 100
		if val, ok := r.Contributions[key]; ok {
			contribution = float64(val) / 100
		}
		source := "ASSET_CONTEXT"
		if x, ok := data[key]; ok && x.Found {
			source = x.Source
			evidenceID = x.ID
			observed = x.Verified
		}
		var value any
		if normalized != nil {
			value = strconv.FormatFloat(normalized.(float64), 'f', 1, 64)
		}
		_, err = tx.ExecContext(c.Request.Context(), "INSERT INTO risk_factor_values(id,organization_id,risk_assessment_id,factor_key,value_text,source,observed_at,normalized_value,weight,contribution,evidence_id) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10)", orgID(c), id, key, value, source, observed, normalized, weight, contribution, evidenceID)
		if err != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
	}
	if auditOp(tx, orgID(c), userID(c), "risk.assess", "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id, "calculation_status": r.Status, "risk_score": score, "risk_class": class, "missing_reasons": reasons, "methodology": riskcalc.Methodology}})
}

func (a *AuthAPI) currentRisk(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var id, status, method string
	var score sql.NullFloat64
	var class sql.NullString
	var reasons []byte
	var at time.Time
	err := a.db.QueryRowContext(c.Request.Context(), "SELECT id,calculation_status,methodology_version,risk_score,risk_class,missing_reasons,assessed_at FROM risk_assessments WHERE organization_id=$1 AND finding_id=$2 ORDER BY assessed_at DESC,id DESC LIMIT 1", orgID(c), c.Param("findingID")).Scan(&id, &status, &method, &score, &class, &reasons, &at)
	if err != nil {
		fail(c, 404, "NOT_FOUND", "Risk assessment not found")
		return
	}
	var outdated bool
	_ = a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM findings f JOIN targets t ON t.organization_id=f.organization_id AND t.id=f.target_id JOIN asset_context_history h ON h.organization_id=t.organization_id AND h.asset_id=t.asset_id WHERE f.organization_id=$1 AND f.id=$2 AND h.changed_at>$3) OR EXISTS(SELECT 1 FROM finding_context_evidence e WHERE e.organization_id=$1 AND e.finding_id=$2 AND e.created_at>$3) OR EXISTS(SELECT 1 FROM finding_context_evidence e WHERE e.organization_id=$1 AND e.finding_id=$2 AND e.kind IN ('EXPLOITABILITY','THREAT') GROUP BY e.kind HAVING (e.kind='EXPLOITABILITY' AND max(e.verified_at)<now()-interval '30 days') OR (e.kind='THREAT' AND max(e.verified_at)<now()-interval '7 days'))", orgID(c), c.Param("findingID"), at).Scan(&outdated)
	var value any
	if score.Valid {
		value = score.Float64
	}
	var classValue any
	if class.Valid {
		classValue = class.String
	}
	c.JSON(200, gin.H{"status": "ok", "data": gin.H{"id": id, "calculation_status": status, "methodology": method, "risk_score": value, "risk_class": classValue, "missing_reasons": json.RawMessage(reasons), "assessed_at": at, "outdated": outdated}})
}

func (a *AuthAPI) riskHistory(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,calculation_status,risk_score,risk_class,assessed_at FROM risk_assessments WHERE organization_id=$1 AND finding_id=$2 ORDER BY assessed_at DESC,id DESC LIMIT 100", orgID(c), c.Param("findingID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, status string
		var score sql.NullFloat64
		var class sql.NullString
		var at time.Time
		if rows.Scan(&id, &status, &score, &class, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		var value any
		if score.Valid {
			value = score.Float64
		}
		var classValue any
		if class.Valid {
			classValue = class.String
		}
		out = append(out, gin.H{"id": id, "calculation_status": status, "risk_score": value, "risk_class": classValue, "assessed_at": at})
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}

func (a *AuthAPI) riskFactors(c *gin.Context) {
	if !findingAccess(a, c) || !validID(c, "riskID") {
		return
	}
	var exists bool
	if a.db.QueryRowContext(c.Request.Context(), "SELECT EXISTS(SELECT 1 FROM risk_assessments WHERE organization_id=$1 AND finding_id=$2 AND id=$3)", orgID(c), c.Param("findingID"), c.Param("riskID")).Scan(&exists) != nil || !exists {
		fail(c, 404, "NOT_FOUND", "Risk assessment not found")
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT factor_key,value_text,source,observed_at,normalized_value,weight,contribution FROM risk_factor_values WHERE organization_id=$1 AND risk_assessment_id=$2 ORDER BY factor_key", orgID(c), c.Param("riskID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var key, source string
		var value sql.NullString
		var at sql.NullTime
		var norm, weight, contrib sql.NullFloat64
		if rows.Scan(&key, &value, &source, &at, &norm, &weight, &contrib) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"factor": key, "normalized": nil, "weight": weight.Float64, "contribution": nil}
		if norm.Valid {
			item["normalized"] = norm.Float64
		}
		if contrib.Valid {
			item["contribution"] = contrib.Float64
		}
		if a.analyst(c) {
			item["source"] = source
			item["observed_at"] = at.Time
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
