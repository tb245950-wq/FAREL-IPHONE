# Phase 07 screen-to-API matrix

All paths below are existing Go routes, reached by the portal through `/backend`. `{org}` means the active server-validated organization ID. List results are paginated where the backend supports page/limit.

| Screen | Reads | Mutations / limitations |
|---|---|---|
| Account | `/auth/me` | `/auth/login`, `/auth/logout`, `/auth/invitations/accept`, `/auth/recovery`, `/auth/reset`, `/auth/password` |
| Overview | `/auth/me`, `/organizations/{org}/permissions` | No aggregation/report API; unavailable state shown |
| Assets | `/{org}/assets`, `/{org}/assets/{assetID}`, `/{org}/assets/{assetID}/context`, `/context/history` | Asset create/PATCH/archive; context PATCH with source and justification |
| Targets/scopes | `/{org}/targets`, `/{org}/targets/{targetID}`, `/{org}/targets/{targetID}/scopes` | Target create/PATCH/archive; scope draft/approve/revoke; no active scan |
| Assessments | `/{org}/assessments`, detail, `/runs`, `/history` | Create with approved scope; `/import` accepts Nuclei JSONL or ZAP JSON as bounded offline text |
| Findings | `/{org}/findings` with `q/status/severity/sort/page`, detail, `/occurrences`, `/history` | Analyst `/analysis`, `/analyst-severity` |
| Risk/priority | Finding `/context-evidence`, `/risk-assessments/current`, history/factors, `/predictions`, `/priority-decisions` | Analyst evidence POST, risk POST, manual decision; accept/override only when a genuine prediction exists. `/predictions/request` remains unavailable. |
| Remediation | `/{org}/remediation-tasks`, detail/history/notes/evidence/verifications` | Task create/reassign/progress/notes/evidence, authenticated evidence download, `/reassessments`, verification start/decision, finding close/reopen |
| Administration | `/{org}`, `/members`, `/roles`, role detail/history, `/role-assignments`, target scopes | Membership PATCH, invitation POST, custom role create/PATCH/grants/archive, assignment create/revoke, scope approval/revoke |
| Settings | `/auth/me` | `/auth/password`; profile-update API absent |

Routes use the OpenAPI contract at `docs/api/openapi.yaml` and backend handlers as the source of request fields. In this table `/{org}` abbreviates `/organizations/{org}`. Every server rejection is surfaced; no dummy data replaces a failed request.
