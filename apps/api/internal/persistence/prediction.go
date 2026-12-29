package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"vulnsight/api/internal/mlclient"
)

// SavePrediction is an internal boundary; no HTTP route accepts these identifiers or features from a browser.
func SavePrediction(ctx context.Context, db *sql.DB, org, finding, risk, model, actor string, request mlclient.Request, response mlclient.Response, provenance string) (string, error) {
	if provenance != "REAL" && provenance != "MOCK" {
		return "", errors.New("invalid prediction provenance")
	}
	if request.ContractVersion != "v1" || response.ContractVersion != "v1" || request.RequestID == "" || request.FeatureSchemaVersion == "" || request.RequestedModelVersion == "" || !json.Valid(request.Features) || response.RequestID != request.RequestID || response.FeatureSchemaVersion != request.FeatureSchemaVersion || response.ModelVersion != request.RequestedModelVersion || response.PredictedAt.IsZero() || response.PredictedAt.After(time.Now().Add(5*time.Minute)) || response.Confidence != nil || !(response.PredictedPriority == "P1" || response.PredictedPriority == "P2" || response.PredictedPriority == "P3" || response.PredictedPriority == "P4") {
		return "", errors.New("invalid prediction response")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var valid bool
	err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM risk_assessments r JOIN ml_models m ON m.id=$4 WHERE r.organization_id=$1 AND r.finding_id=$2 AND r.id=$3 AND r.calculation_status='COMPLETE' AND m.model_version=$5 AND m.feature_schema_version=$6 AND length(m.artifact_digest)>0)", org, finding, risk, model, response.ModelVersion, response.FeatureSchemaVersion).Scan(&valid)
	if err != nil || !valid {
		return "", errors.New("model or risk assessment mismatch")
	}
	var id string
	err = tx.QueryRowContext(ctx, "INSERT INTO ml_predictions(id,organization_id,risk_assessment_id,finding_id,model_id,request_id,feature_snapshot,predicted_priority,predicted_at,prediction_provenance) VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id", org, risk, finding, model, request.RequestID, request.Features, response.PredictedPriority, response.PredictedAt, provenance).Scan(&id)
	if err != nil {
		return "", errors.New("prediction persistence failed")
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO audit_logs(id,organization_id,actor_id,action,object_type,object_id,outcome) VALUES(gen_random_uuid(),$1,$2,'prediction.created','prediction',$3,'success')", org, actor, id)
	if err != nil {
		return "", errors.New("prediction audit failed")
	}
	if err = tx.Commit(); err != nil {
		return "", errors.New("prediction persistence failed")
	}
	return id, nil
}
