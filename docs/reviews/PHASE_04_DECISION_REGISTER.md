# Phase 04 owner design decisions

**Approved by project owner in this conversation on 2026-12-28.** Source: “VULNSIGHT — PHASE 04A OWNER DESIGN DECISIONS” prompt. Reconciled with the local Requirements Master XLSX dated 2026-11-26, Goose 1–7, Phase 03 authorization matrix and current OpenAPI. This is owner design approval; no lecturer approval or FR/TC verification is inferred.

| ID | Decision and implementation boundary |
|---|---|
| DEC-P04-01 | Asset name/kind/status only. Criticality/exposure deferred to Phase 05 FR-037 and ML feature review. |
| DEC-P04-02 | Offline import of Nuclei JSONL and ZAP Traditional JSON only. No scanner execution or URL fetching. Parser v1 accepts documented shapes; unsupported variants fail closed. |
| DEC-P04-03 | Finding identity v1 includes tenant, target, source tool, scanner identifier, HTTP method, vulnerability location and conservative canonical URL. Cross-tool identities never merge. Original endpoint stays on occurrence. |
| DEC-P04-04 | Analyst drafts an explicit target scope with boundary, activity, owner/representative reference and validity. A different organization Administrator approves or revokes it; approval is a new non-delegable tenant permission and does not grant Analyst business mutation. EXPIRED is derived from valid_until. |
| DEC-P04-05 | Import requires current approved scope, authorized target/assessment and source activity time inside validity. Every record must fit the boundary; one rejected record rolls back the report. |
| DEC-P04-06 | Analyst may append note/description independently of scanner data. Original scanner fields and provenance remain immutable. Analyst severity is deferred because its separate assessment model belongs with Phase 05 risk decisions. |
| DEC-P04-07 | Phase 04 assessment lifecycle is draft to completed after offline import, or draft to cancelled; imported run is succeeded. No active scanner run or verification/closure/reopening transition. |
| DEC-P04-08 | Phase 03 role/tenant/assignment rules remain. `scope.approve` and `scope.revoke` are non-delegable Administrator governance permissions. Analyst uses `target.create` to draft scope and `assessment.create/import` for offline records. |
| DEC-P04-09 | Goose 1–7 remain intact. New migration only for scope state/history, immutable source occurrence fields and analyst annotations; provision expands narrow runtime grants. |
| DEC-P04-10 | Two-tenant synthetic integration tests cover owner-listed security cases; FR-065/066 stay PLANNED/NOT TESTED while sandbox execution is absent. |

The Administrator scope approval is an explicit new owner-approved governance action, distinct from assessment execution, target management and finding modification. It therefore does not conflict with the Phase 03 denial of implicit Analyst privileges. Approval records the asset owner or representative and evidence reference supplied by the Analyst; the Administrator attests review. The application cannot independently establish legal authority of an external party from a reference string. Production process must verify evidence outside the application before approval.
