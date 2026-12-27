from fastapi.testclient import TestClient

from app import main


client = TestClient(main.app)

PREDICT_BODY = {
    "cve_id": "CVE-2026-0001",
    "cvss_base_score": 8.1,
    "epss_score": 0.72,
    "in_cisa_kev": 0,
    "is_network_access": 1,
    "is_internet_facing": 1,
    "asset_criticality": 4,
    "has_pii_data": 0,
}


def test_health_reports_liveness_without_claiming_readiness(monkeypatch):
    monkeypatch.setattr(main, "model", None)
    response = client.get("/health")
    assert response.status_code == 200
    assert response.json() == {"status": "ok", "service": "ml-service"}


def test_ready_is_503_when_model_is_unavailable(monkeypatch):
    monkeypatch.setattr(main, "model", None)
    monkeypatch.setattr(main, "model_state", "model_missing")
    response = client.get("/ready")
    assert response.status_code == 503
    assert response.json()["detail"]["reason"] == "model_missing"


def test_predict_is_503_without_model(monkeypatch):
    monkeypatch.setattr(main, "model", None)
    response = client.post("/predict", json=PREDICT_BODY)
    assert response.status_code == 503


def test_predict_preserves_response_contract_with_model(monkeypatch):
    class StubModel:
        def predict(self, features):
            assert features.shape == (1, 7)
            return [1]

        def predict_proba(self, features):
            return [[0.1, 0.8, 0.05, 0.05]]

    monkeypatch.setattr(main, "model", StubModel())
    response = client.post("/predict", json=PREDICT_BODY)
    assert response.status_code == 200
    assert response.json() == {
        "cve_id": "CVE-2026-0001",
        "predicted_severity": "P2 - High",
        "confidence": 0.8,
    }


def test_model_loader_refuses_unpinned_artifact(tmp_path, monkeypatch):
    artifact = tmp_path / "severity_model.pkl"
    artifact.write_bytes(b"untrusted")
    monkeypatch.setattr(main, "MODEL_PATH", artifact)
    monkeypatch.setattr(main, "EXPECTED_MODEL_SHA256", "")
    monkeypatch.setattr(main.joblib, "load", lambda *_: (_ for _ in ()).throw(AssertionError("must not deserialize")))
    loaded, state = main._load_verified_model()
    assert loaded is None
    assert state == "model_unverified"
