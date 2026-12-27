"""VulnSight severity inference API with explicit model readiness."""

import hashlib
import os
from pathlib import Path
from typing import Any

import joblib
import numpy as np
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

app = FastAPI(title="VulnSight ML Service", version="0.2.0")

MODEL_DIR = Path(os.environ.get("MODEL_DIR", "/app/models"))
MODEL_PATH = MODEL_DIR / "severity_model.pkl"
EXPECTED_MODEL_SHA256 = os.environ.get("MODEL_SHA256", "").strip().lower()
severity_labels = {0: "P1 - Critical", 1: "P2 - High", 2: "P3 - Medium", 3: "P4 - Low"}


def _load_verified_model() -> tuple[Any | None, str]:
    """Load only when an operator supplied a trusted, matching SHA-256 pin.

    joblib uses pickle internally. A model artifact is executable input, so an
    unpinned file in a writable volume is never deserialized.
    """
    if not MODEL_PATH.is_file():
        return None, "model_missing"
    if len(EXPECTED_MODEL_SHA256) != 64:
        return None, "model_unverified"
    try:
        actual = hashlib.sha256(MODEL_PATH.read_bytes()).hexdigest()
        if actual != EXPECTED_MODEL_SHA256:
            return None, "model_checksum_mismatch"
        loaded = joblib.load(MODEL_PATH)
        if not callable(getattr(loaded, "predict", None)) or not callable(
            getattr(loaded, "predict_proba", None)
        ):
            return None, "model_interface_invalid"
        return loaded, "ready"
    except Exception:
        # Keep diagnostics generic: avoid exposing artifact details in HTTP output.
        return None, "model_load_failed"


model, model_state = _load_verified_model()


class ScanInput(BaseModel):
    cve_id: str
    cvss_base_score: float = Field(ge=0, le=10)
    epss_score: float = Field(ge=0, le=1)
    in_cisa_kev: int = Field(ge=0, le=1)
    is_network_access: int = Field(ge=0, le=1)
    is_internet_facing: int = Field(ge=0, le=1)
    asset_criticality: int = Field(ge=1, le=5)
    has_pii_data: int = Field(ge=0, le=1)


@app.get("/health")
def health() -> dict[str, str]:
    """Process liveness only; it does not imply model or business readiness."""
    return {"status": "ok", "service": "ml-service"}


@app.get("/ready")
def ready() -> dict[str, str]:
    if model is None:
        raise HTTPException(status_code=503, detail={"status": "not_ready", "reason": model_state})
    return {"status": "ready", "service": "ml-service", "model": "ready"}


@app.post("/predict")
def predict_severity(data: ScanInput) -> dict[str, str | float]:
    if model is None:
        raise HTTPException(status_code=503, detail="Inference is unavailable: no verified model is loaded.")

    features = np.array(
        [[
            data.cvss_base_score,
            data.epss_score,
            data.in_cisa_kev,
            data.is_network_access,
            data.is_internet_facing,
            data.asset_criticality,
            data.has_pii_data,
        ]]
    )
    pred_idx = int(model.predict(features)[0])
    if pred_idx not in severity_labels:
        raise HTTPException(status_code=503, detail="Inference is unavailable: model returned an unsupported class.")
    probs = model.predict_proba(features)[0]
    return {
        "cve_id": data.cve_id,
        "predicted_severity": severity_labels[pred_idx],
        "confidence": float(np.max(probs)),
    }