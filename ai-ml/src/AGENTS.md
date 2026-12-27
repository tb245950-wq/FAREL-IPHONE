# AI/ML source agent guidance

Baca parent `../AGENTS.md` dan `../governance/FEATURE_ENGINEERING_POLICY.md`, `DATA_LEAKAGE_POLICY.md`, `MODEL_TRAINING_POLICY.md`, `AI_SECURITY_POLICY.md` serta gate yang relevan. Source di sini adalah riset/pipeline, bukan runtime API. Implementasi dan dependency memerlukan scope user serta gate terkait; gunakan train-only fitting dan provenance. Jangan mengubah inference service atau aplikasi lain tanpa instruksi yang sesuai.
