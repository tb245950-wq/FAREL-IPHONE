# ML runtime agent guidance

Baca root `../../AGENTS.md`, `../../ai-ml/AGENTS.md`, `../../ai-ml/governance/MODEL_DEPLOYMENT_POLICY.md`, `AI_SECURITY_POLICY.md`, `HUMAN_IN_THE_LOOP_POLICY.md`, dan `../../docs/07-machine-learning/INFERENCE_DATA_CONTRACT.md` sebelum perubahan runtime. Runtime tetap FastAPI dan dipanggil Go API; training/research baru direncanakan di `../../ai-ml/`. Kontrak yang didokumentasikan masih PROPOSED dan berbeda dari kode saat ini.

Jaga manual fallback, pemisahan prediction/analyst decision dan trusted artifact provenance; jangan deserialize joblib/pickle yang tidak tepercaya. Jangan klaim controls atau gates telah terimplementasi. Perubahan source, dependency dan deployment harus sesuai otorisasi user dan gate yang berlaku.
