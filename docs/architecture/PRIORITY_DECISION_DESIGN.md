# Analyst priority decision design

**Owner source:** Phase 05 request, ML dependency adjustment and final decisions, 2026-12-29. Security Analyst retains the final P1–P4 decision. Contextual risk class is not automatically converted to priority.

`priority_decisions` is append-only. New rows carry explicit `MANUAL`, `ACCEPT` or `OVERRIDE` decision type and provenance. MANUAL has no prediction and requires justification, including when risk assessment abstains or ML is down. ACCEPT uses a same-tenant/finding `REAL` recommendation. OVERRIDE requires a different selected P1–P4 value and justification; the original immutable prediction is retained. A `MOCK` prediction cannot be accepted or overridden through operational routes. Decision history is tenant and assignment scoped. Audit records actor, action and finding.

Administrator, Developer and custom roles cannot mutate risk evidence or decisions. Developer/custom read access uses the Phase 03 assigned-task condition; no implicit organization-wide visibility is granted. The real inference path is disabled until Phase 05H, so only manual decisions can currently be produced by normal runtime. No remediation task execution, verification, closure or reopening is introduced.
