package httpapi

import (
	"database/sql"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func validPriority(value string) bool {
	return value == "P1" || value == "P2" || value == "P3" || value == "P4"
}

func (a *AuthAPI) requestPrediction(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	// No approved priority model or feature contract is deployed.
	fail(c, 503, "ML_UNAVAILABLE", "Priority inference is unavailable; manual decision remains available")
}

func (a *AuthAPI) predictions(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT p.id,p.predicted_priority,p.predicted_at,m.model_version,p.prediction_provenance,p.confidence FROM ml_predictions p JOIN ml_models m ON m.id=p.model_id WHERE p.organization_id=$1 AND p.finding_id=$2 AND p.prediction_provenance='REAL' ORDER BY p.predicted_at DESC,p.id DESC LIMIT 100", orgID(c), c.Param("findingID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, priority, model, provenance string
		var at time.Time
		var confidence sql.NullFloat64
		if rows.Scan(&id, &priority, &at, &model, &provenance, &confidence) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": id, "priority": priority, "model_version": model, "predicted_at": at, "provenance": provenance, "confidence": nil}
		if confidence.Valid {
			item["confidence"] = confidence.Float64
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out, "ml_available": false})
}

func (a *AuthAPI) manualPriority(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct {
		Priority      string `json:"priority"`
		Justification string `json:"justification"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !validPriority(in.Priority) || !validText(in.Justification, 1000) {
		fail(c, 400, "INVALID_DECISION", "Priority and justification required")
		return
	}
	a.savePriority(c, "MANUAL", in.Priority, strings.TrimSpace(in.Justification), "")
}

func (a *AuthAPI) acceptPriority(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct {
		PredictionID string `json:"predictionID"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !uuidPattern.MatchString(in.PredictionID) {
		fail(c, 400, "INVALID_DECISION", "Prediction ID required")
		return
	}
	a.savePriority(c, "ACCEPT", "", "Accepted recommendation", in.PredictionID)
}

func (a *AuthAPI) overridePriority(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	var in struct {
		PredictionID  string `json:"predictionID"`
		Priority      string `json:"priority"`
		Justification string `json:"justification"`
	}
	if !strictBody(c, &in, 8192) {
		return
	}
	if !uuidPattern.MatchString(in.PredictionID) || !validPriority(in.Priority) || !validText(in.Justification, 1000) {
		fail(c, 400, "INVALID_DECISION", "Valid prediction, priority and justification required")
		return
	}
	a.savePriority(c, "OVERRIDE", in.Priority, strings.TrimSpace(in.Justification), in.PredictionID)
}

func (a *AuthAPI) savePriority(c *gin.Context, kind, priority, reason, predictionID string) {
	tx, err := a.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer tx.Rollback()
	var pred any
	if predictionID != "" {
		var recommended, provenance string
		err = tx.QueryRowContext(c.Request.Context(), "SELECT predicted_priority,prediction_provenance FROM ml_predictions WHERE organization_id=$1 AND finding_id=$2 AND id=$3", orgID(c), c.Param("findingID"), predictionID).Scan(&recommended, &provenance)
		if err != nil || provenance != "REAL" {
			fail(c, 404, "NOT_FOUND", "Prediction not found")
			return
		}
		if kind == "ACCEPT" {
			priority = recommended
		}
		if kind == "OVERRIDE" && priority == recommended {
			fail(c, 400, "INVALID_DECISION", "Override must change the recommendation")
			return
		}
		pred = predictionID
	}
	var id string
	err = tx.QueryRowContext(c.Request.Context(), "INSERT INTO priority_decisions(id,organization_id,finding_id,prediction_id,decided_by,priority,reason,decision_type,provenance) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8) RETURNING id", orgID(c), c.Param("findingID"), pred, userID(c), priority, reason, kind, kind).Scan(&id)
	if err != nil || auditOp(tx, orgID(c), userID(c), "priority."+strings.ToLower(kind), "finding", c.Param("findingID")) != nil || tx.Commit() != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	c.JSON(201, gin.H{"status": "ok", "data": gin.H{"id": id, "priority": priority, "provenance": kind}})
}

func (a *AuthAPI) priorityHistory(c *gin.Context) {
	if !findingAccess(a, c) {
		return
	}
	rows, err := a.db.QueryContext(c.Request.Context(), "SELECT id,priority,decision_type,provenance,prediction_id,reason,decided_at FROM priority_decisions WHERE organization_id=$1 AND finding_id=$2 ORDER BY decided_at DESC,id DESC LIMIT 100", orgID(c), c.Param("findingID"))
	if err != nil {
		fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
		return
	}
	defer rows.Close()
	out := []gin.H{}
	for rows.Next() {
		var id, priority string
		var kind, provenance, pred, reason sql.NullString
		var at time.Time
		if rows.Scan(&id, &priority, &kind, &provenance, &pred, &reason, &at) != nil {
			fail(c, 503, "DB_UNAVAILABLE", "Service unavailable")
			return
		}
		item := gin.H{"id": id, "priority": priority, "provenance": provenance.String, "decision_type": kind.String, "prediction_id": pred.String, "at": at}
		if a.analyst(c) {
			item["justification"] = reason.String
		}
		out = append(out, item)
	}
	c.JSON(200, gin.H{"status": "ok", "data": out})
}
