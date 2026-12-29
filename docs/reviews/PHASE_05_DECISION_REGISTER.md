# Phase 05A consolidated decision register

**Owner resolution, 2026-12-29:** The project owner approved DEC-P05-01–12 in the “PHASE 05A FINAL OWNER DECISIONS” prompt in this conversation. This supersedes the earlier `OWNER_REVIEW_REQUIRED` review state. Reconciliation against the unchanged November 26 Requirements Master found no contradiction: FR-036–039 require CVSS/contextual risk but prescribe no competing values or formula, FR-040–048 preserve P1–P4 Analyst validation, and FR-064 requires tenant isolation. **Phase 05A: COMPLETE for the approved backend design.** Real-model features, confidence and evaluation remain Phase 05H `WAITING_FOR_ML_TEAM`; this owner decision is not lecturer acceptance or evidence that a model exists.

| Decision | Approved operational rule | Schema/security impact |
|---|---|---|
| DEC-P05-01–03 | Criticality 1–5 with owner-provided VERY_LOW through CRITICAL meanings; NULL unassessed. Exposure INTERNET/INTERNAL/ISOLATED/UNKNOWN, existing rows UNKNOWN. Analyst-only context updates with reason, source and history. | Nullable criticality and validated exposure on assets; immutable history; non-delegable `asset.context.update`. |
| DEC-P05-04 | CVSS 3.0, 3.1, 4.0; version-specific complete vector validation and score consistency; source-reported score without vector requires version/provenance. Original scanner evidence retained. | Append-only CVSS evidence separate from original occurrences; no inferred score/version or conversion. |
| DEC-P05-05–06 | Exploitability CONFIRMED/NOT_OBSERVED/UNKNOWN (30-day freshness); threat ACTIVE/NOT_OBSERVED/UNKNOWN (7-day freshness). Approved source/reference/time required; stale becomes UNKNOWN for new calculations. No automatic collection. | Append-only tenant finding evidence; `finding.context.update` non-delegable, read via finding scope. |
| DEC-P05-07 | Analyst INFO/LOW/MEDIUM/HIGH/CRITICAL severity is separate, justified and historical; never a second weighted risk factor. | Append-only severity records; `finding.severity.update` non-delegable. |
| DEC-P05-08–11 | `CONTEXTUAL_RISK_WEIGHTED_V1`: R=.40V+.25C+.15E+.10X+.10T. Normalize C=2×criticality; E=10/5/2; X=10/0; T=10/0. Round half up to two decimals, classes LOW 0–3.99, MEDIUM 4–6.99, HIGH 7–8.99, CRITICAL 9–10. All five valid factors mandatory; otherwise persist INSUFFICIENT_DATA with NULL score/class and reasons. Snapshot factors, weights, contributions, source and time; historical rows immutable. | Add risk status/output/snapshot columns and factor metadata. Correlation between X and T can double-count related intelligence; score is an engineering policy measure, not a calibrated probability. No mapping to P1–P4. |
| DEC-P05-12 | No trained priority model. Isolate adapter, use explicitly identified test-only mock, keep real inference disabled, allow justified manual P1–P4 decisions. | Explicit decision provenance; `priority.manual` non-delegable. Mock cannot be accepted as a real operational recommendation. |

**Reference calculations:** A = 9.40 CRITICAL; B = 4.25 MEDIUM; C = INSUFFICIENT_DATA with NULL score/class. These fixtures are owner-approved expected outputs, not model evaluation.

**Implementation boundary:** Existing Phase 03/04 permissions and tenant/assignment predicates remain. No permission is inferred from the role name alone. CVSS scoring uses the version-specific FIRST-defined calculation, while the contextual weights are owner engineering policy. Phase 05H still needs feature contract, trusted artifact, actual FastAPI inference, and quality evidence. No AI/ML team file is modified.

## Superseded review state

The earlier `OWNER_REVIEW_REQUIRED` proposal was resolved by the owner decisions above. The Requirements Master and AI/ML team files remain unchanged. Phase 05H still requires an approved real-model feature contract, trained artifact, service integration and evaluation evidence.
