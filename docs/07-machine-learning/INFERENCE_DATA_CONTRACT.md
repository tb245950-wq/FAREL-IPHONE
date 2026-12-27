# Inference data contract

**Tujuan:** kontrak API→ML dan histori prediksi; **Scope:** usulan synchronous classification; **Status:** PROPOSED, tidak kompatibel dengan endpoint saat ini. **Sumber:** overview, ML_DATA_DESIGN, `apps/ml-service/app/main.py`. **Requirement:** TRACEABILITY_PENDING. **Asumsi:** private network + autentikasi service, waktu UTC; schema fitur final belum disetujui. **Open decisions:** ADR-P11 dan validasi model. **Acceptance:** contract tests, invalid/timeouts, manual fallback dan provenance model diuji sebelum integrasi.

Request illustratif (nilai hanya contoh, tidak berarti ground truth):
```json
{"request_id":"550e8400-e29b-41d4-a716-446655440000","feature_schema_version":"proposed-v1","requested_model_version":"candidate-v1","features":{"cvss_score":8.1,"epss_score":null,"kev":false,"exposure":"internet","asset_criticality":4}}
```
Response berhasil:
```json
{"request_id":"550e8400-e29b-41d4-a716-446655440000","feature_schema_version":"proposed-v1","model_version":"candidate-v1","status":"succeeded","predicted_priority":"P2","confidence":0.7,"class_probabilities":{"P1":0.1,"P2":0.7,"P3":0.15,"P4":0.05},"predicted_at":"2026-01-01T00:00:00Z"}
```
Error illustratif: `{"request_id":"...","status":"failed","code":"MODEL_UNAVAILABLE","message":"Inference unavailable"}`; 422 untuk invalid input, 503 unavailable, 504 timeout di API. Contract versi final dan error status lintas jaringan perlu disepakati. Validasi id, schema/model, tipe/range, waktu, class, probabilitas finite [0,1] dan jumlah mendekati 1 bila ada; jangan gunakan response mismatch atau prediction lama sebagai hasil baru. Probability/calibration tidak dijamin. Timeout dan invalid output tidak menghasilkan prediction sukses; API mencatat kegagalan aman dan memungkinkan analyst memutuskan manual. Sistem tidak memaparkan raw exception.

API menyimpan feature snapshot terstruktur terbatas, model ID/version, request ID, priority, confidence/probabilities dan waktu sebagai immutable record; decision baru menyimpan analyst, priority, alasan override/manual dan waktu, tidak menimpa prediksi. **Security:** authenticated service-to-service, request limits, timeout, data minimization dan trusted model artifact. **Business:** label P1–P4 adalah priority, bukan severity. Contract current memakai `cve_id`, `predicted_severity` dan `confidence` tanpa metadata ini; perubahan implementasi memerlukan review dan kompatibilitas.
