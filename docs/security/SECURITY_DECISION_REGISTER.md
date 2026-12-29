# Phase 03 security decision register

**Owner source/date:** Phase 03A approval prompt and attached policy images, final FR-011/012 authorization prompt, and read-only delegation follow-up in this conversation, 2026-12-28. Reconciled with the locally supplied Requirements Master XLSX dated November 26, 2026. These are owner decisions, not lecturer approval or functional FR acceptance. Phase 03A design gate is COMPLETE.

| ID | Current decision | Implementation / evidence |
|---|---|---|
| SEC-01 | Administrator is organization-scoped, not global; self role change and last active Administrator removal are forbidden. | API membership and role transactions; two-tenant and concurrent negative tests. |
| SEC-02 | Three canonical system roles remain immutable; FR-011 additionally permits organization-owned custom role lifecycle/grants. FR-012 covers assignment separately. | Goose v6–7, role API and history; no master FR wording changed. |
| SEC-03 | Custom roles receive only dashboard.read, target.read, finding.read, finding.history.read, prediction.read, remediation.read and reassessment.read, each tenant- and assigned-task-scoped. All write, admin, audit, verification and closure keys are non-delegable. | Database grant guard, API allowlist and negative tests. Future business routes remain unimplemented. |
| SEC-04 | Opaque server-managed sessions; Argon2id; 30-minute idle and eight-hour absolute timeout; HttpOnly/SameSite=Lax and HTTPS Secure cookie; strict Origin CSRF check. | Auth API and positive/negative session tests; no production TLS endpoint tested. |
| SEC-05 | Verified-email recovery intent and invitation onboarding; hashed 15-minute reset and 24-hour invitation tokens; single-use, replay prevention; no public registration. | Synthetic local mail and API tests. Real email delivery/ownership remains unverified. |
| SEC-06 | Five failed logins in 15 minutes by account or source as initial configurable policy; no permanent lockout. | Validated environment settings and integration test; shared-address denial-of-service remains a risk. |
| SEC-07 | Distinct bootstrap, migration and non-superuser runtime database roles; no incomplete RLS policy. | Provision/startup guards, isolated PostgreSQL 17 privilege tests. RLS remains off. |

The prior fixed-role-only conflict was resolved by the owner's final decision; it is retained only in historical review records. The [authorization matrix](AUTHORIZATION_MATRIX.md) defines operations and requirement traceability. The [Phase 03 test report](../testing/PHASE_03_TEST_REPORT.md) separates implemented checks from future business contracts.
