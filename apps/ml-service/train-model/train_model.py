import joblib
import numpy as np
from sklearn.ensemble import RandomForestClassifier

# 1. Dataset Sintetis Menggunakan NumPy Array
# Fitur: [cvss, epss, cisa, access_network, internet_facing, criticality, has_pii]
X = np.array([
    [9.8, 0.95, 1, 1, 1, 5, 1],
    [7.5, 0.40, 0, 1, 1, 4, 1],
    [5.3, 0.10, 0, 0, 0, 2, 0],
    [3.1, 0.02, 0, 0, 0, 1, 0],
    [8.6, 0.88, 1, 1, 1, 5, 1],
    [6.5, 0.15, 0, 1, 0, 3, 0],
])

# Target Label: 0=P1, 1=P2, 2=P3, 3=P4
y = np.array([0, 1, 2, 3, 0, 2])

# 2. Train Model Random Forest
model = RandomForestClassifier(n_estimators=100, random_state=42)
model.fit(X, y)

# 3. Simpan Model ke File
joblib.dump(model, "severity_model.pkl")
print(" Model Random Forest berhasil dilatih dan disimpan sebagai 'severity_model.pkl'!")