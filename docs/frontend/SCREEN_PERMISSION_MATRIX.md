# Phase 07 screen-to-permission matrix

These keys are the effective values from `/organizations/{id}/permissions`. A hidden navigation item does not replace backend authorization. All Developer/custom-role reads still require current task assignment and resource ownership; membership/tenant checks apply to every screen.

| Screen or action | Required key(s) | Administrator | Security Analyst | Developer | Custom role |
|---|---|---|---|---|---|
| Overview, profile, password | authenticated session | ✓ | ✓ | ✓ | ✓ |
| Assets and targets read | `target.read` | — | organization | assigned | assigned, if delegated |
| Asset/target mutation | `target.create/update/archive` | — | ✓ | — | — |
| Asset context change | `asset.context.update` | — | ✓ | — | — |
| Scope review/decision | `scope.approve/revoke` | ✓ | — | — | — |
| Scope preparation | `target.create` | — | ✓ | — | — |
| Assessment create/import | `assessment.create/import` | — | ✓ | — | — |
| Finding read/history | `finding.read`, `finding.history.read` | — | organization | assigned | assigned, if delegated |
| Finding annotation/severity/context | `finding.update`, `finding.severity.update`, `finding.context.update` | — | ✓ | — | — |
| Risk assessment and manual priority | `risk.assess`, `priority.manual` | — | ✓ | — | — |
| Genuine prediction read | `prediction.read` | — | organization | assigned | assigned, if delegated |
| Recommendation accept/override | `priority.accept/override` | — | ✓ when genuine prediction exists | — | — |
| Task read/history | `remediation.read` | — | organization | assigned | assigned, if delegated |
| Task assignment/reassignment | `remediation.assign` | — | ✓ | — | — |
| Task progress/note/evidence upload | `remediation.progress.update`, `remediation.note.add`, `remediation.evidence.add` | — | — | assigned | — |
| Evidence file retrieval | `remediation.evidence.read` | — | ✓ | assigned | — |
| Reassessment read/create | `reassessment.read/create` | — | ✓ | assigned read | assigned read if delegated |
| Verification, close, reopen | `verification.decide`, `finding.close/reopen` | — | ✓ | — | — |
| Organization members/invitations | `member.read/suspend/invite` | ✓ | — | — | — |
| Role operations and assignment | `role.*` | ✓ within own organization | — | — | — |

The approved custom delegation set is only `dashboard.read`, `target.read`, `finding.read`, `finding.history.read`, `prediction.read`, `remediation.read`, `reassessment.read`; it does not include evidence file retrieval. Canonical roles are immutable in the UI and backend. The backend blocks self-role changes, last Administrator removal and scope self-approval.
