# Phase 07 sitemap

**Audit, 2026-12-29:** The separate public website has only `/`; the protected portal has `/`, `/login`, `/forbidden`, `/unauthorized` and the `/backend/[...path]` proxy. The Phase 05/06 workbenches are on the protected root. No approved visual reference or frontend test suite exists. Phase 06 checkpoint: `f364ff4`.

## Public website

`/` contains Home, Platform, Features, Workflow, About and Contact sections. A login link opens the separate portal; no registration link exists. Contact contains no invented address or company details.

## Application portal

| Route | Screen | Backend status |
|---|---|---|
| `/login`, `/invite`, `/forgot-password`, `/reset` | Account access | Implemented auth endpoints; local synthetic mail transport |
| `/` | Work overview and available modules | No dashboard aggregation API; show navigation and unavailable aggregation state |
| `/assets` | Asset inventory and context | Implemented |
| `/targets` | Targets and assessment scopes | Implemented; active scanning disabled |
| `/assessments` | Offline assessment history/import | Implemented |
| `/findings` | Finding search, detail, risk and priority | Implemented; real ML unavailable |
| `/remediation` | Task, evidence, reassessment and verification | Implemented offline |
| `/administration` | Organization, members, invitations, roles, scope approvals | Implemented API subset; no audit-report API |
| `/settings` | Own profile and password change | Read and password change implemented; profile edit API absent |
| `/forbidden`, `/unauthorized` | Access/error guidance | Existing |

All protected routes use the same server session check and organization context. Navigation responds to effective permissions; the Go API is authoritative for every request.
