# Phase 07 screen and component inventory

| Screen | Main states and controls | Backend boundary |
|---|---|---|
| Website | Accessible section navigation, workflow, login entry, planned ML explanation | Static content only |
| Account access | Login, invitation acceptance, recovery/reset, session expiry | Existing auth API; no public sign-up |
| App shell | Sidebar/mobile menu, breadcrumb, organization selector, profile/theme menu | `/auth/me`, `/organizations/{id}/permissions` |
| Work overview | Available modules and assigned-work links | No fabricated metrics; Phase 08 aggregation pending |
| Assets | Paginated list, detail, create/edit/archive, criticality/exposure/history | Analyst mutation only; assigned-resource reads for Developer/custom |
| Targets/scopes | Paginated list, detail, create/edit/archive, scope draft/approval/revoke | Analyst target edits, Administrator scope decision |
| Assessments | Paginated list, detail/runs/history, offline Nuclei/ZAP import | Approved scope required; no scanner execution |
| Findings | Search/filter/sort/page, detail/occurrences/history, separate analyst annotations/severity | Backend redacts sensitive resource context |
| Risk/priority | Current risk/factors/history, missing factors, evidence, manual priority and genuine prediction history | Real inference unavailable; no mock prediction display |
| Remediation | Tasks/assignment/progress, notes, private evidence, reassessment, verification/closure history | Exact task/finding/tenant checks in backend |
| Administration | Organization, members, invitation, canonical/custom roles, assignment and role history | Canonical roles immutable; read-only delegation allowlist |
| Settings | Own email/session and password change | Profile edit and broader account settings unavailable in backend |

Reusable presentation inventory: buttons, fields, selects, textareas, cards, badges, tables with horizontal overflow, pagination, alerts, empty/loading states and timeline. The shell provides breadcrumb text and an account dropdown; confirmation uses the browser's native dialog, and upload uses a labeled native file control. There is no reusable tab component in this iteration. Layout targets 390, 768, 1024 and 1440px with visible focus and text status alongside color.
