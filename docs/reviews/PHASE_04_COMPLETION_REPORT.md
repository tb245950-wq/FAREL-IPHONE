# Phase 04 completion review

**Date:** 2026-12-28. **Branch:** `main`; starting HEAD `37987097f13e0e14f2857c333d83a38152a6ba05`. Work is in the main project directory and remains uncommitted. The prior Phase 03 working-tree changes and user-supplied Requirements Master XLSX were preserved. No push, merge, AI/ML file edit, active scanning or public deployment occurred.

## Gate

Phase 04A design is **COMPLETE**: owner decisions DEC-P04-01–10 were recorded in the [decision register](PHASE_04_DECISION_REGISTER.md) and reconciled with the November 26, 2026 Requirements Master, schema, Phase 03 permissions and OpenAPI. The previous blocker text in the Phase 04A review is historical. Phase 04B–F deliver the approved **offline** core operational scope. This is engineering completion, not functional FR/TC acceptance.

The Phase 04 implementation gate is satisfied for the offline scope after successful isolated PostgreSQL integration and regression checks in the [test report](../testing/PHASE_04_TEST_REPORT.md). FR-065/066 are **not verified**: a controlled sandbox and isolation controls for active scanning do not exist, and the API has no scan route. Active scanning remains a release blocker.

## Implemented

- Asset and target create/list/read/update/archive with tenant predicates, assignment-limited reads, explicit update fields and audit entries. Asset criticality/exposure are deferred to Phase 05.
- Analyst-created draft scope with explicit boundary, activity, validity, authorizing-party/evidence reference; separate organization Administrator approval/revocation, self-approval denial and recorded history. Approval requires human validation of the referenced external owner authorization.
- Assessment create/list/detail, target history, runs/history and draft cancellation. Each assessment requires an approved, valid scope on the same tenant target. Import is the only implemented assessment activity.
- Bounded offline Nuclei JSONL and ZAP Traditional JSON subset import. One transaction validates the whole report and persists source/run/result/definition/finding/occurrence/history/audit; replay of an identical report in the same assessment is idempotent. No imported URL is fetched.
- Versioned conservative finding fingerprint and source provenance; cross-tool and ambiguous identities remain separate. Finding list/search/filter/pagination/sort allowlist, detail, immutable occurrences, append-only analyst notes/descriptions and history. Verification, closure, reopening, ML and remediation decisions are absent.
- Phase 03 permission, membership, tenant and assigned-resource enforcement on each new route. Administrator receives only explicit scope governance permissions, not Analyst mutation privileges. Custom roles remain read-only and assigned-resource scoped.

The new routes are under `/organizations/{organizationID}`: `/assets`, `/assets/{assetID}`, `/assets/{assetID}/archive`; `/targets`, `/targets/{targetID}`, `/targets/{targetID}/archive`, `/targets/{targetID}/scopes`, `/targets/{targetID}/scopes/{scopeID}/approve|revoke`, `/targets/{targetID}/assessments`; `/assessments`, `/assessments/{assessmentID}`, `/assessments/{assessmentID}/runs|history|cancel|import`; `/findings`, `/findings/{findingID}`, `/findings/{findingID}/occurrences|history|analysis`. Method-specific details are in [OpenAPI](../api/openapi.yaml).

## Database and changed areas

Goose migrations 1–7 are preserved; new `00008_phase04.sql` adds scope authorization fields, source occurrence metadata, immutable `finding_annotations` and non-delegable `scope.approve/revoke` grants. A fresh isolated PostgreSQL 17 application of v8 and repeat migration were checked. The runtime role `vulnsight_app` has no superuser, CREATEDB, CREATEROLE or BYPASSRLS attributes and cannot perform unauthorized DDL or change original finding severity. Provisioning adds narrow operational grants after migration. RLS remains disabled; the API binds every operational query to the authenticated organization and checks assignments where applicable.

Code changed in `apps/api/internal/httpapi/{auth,operations,scopes_assessments,import,findings}.go`, tests in `phase04_integration_test.go` and `import_test.go`, migration v8 and `apps/api/cmd/provision/main.go`. OpenAPI, authorization matrix, database design/dictionary/ERD, architecture designs, traceability, roadmap, risk register, README and handover were updated. The portal received no Phase 04 screen because the authorized API and existing protected portal are exercised by API integration tests; Phase 07 retains the full UI workflow.

## Remaining risk and Phase 05 entry

The application cannot establish that an external authorization reference is legally valid; production approval needs an evidence review process. Scanner formats are deliberately narrow and tested with synthetic fixtures; broaden only with approved samples and new tests. The API stores structured provenance and content digest, not the raw report; original artifact retention must be handled separately. No shared production database upgrade or full UI workflow was verified. Phase 05 may start only after its own design reconciliation of FR-037 asset criticality/exposure and ML feature contract; do not treat Phase 04 offline import as FR-065/066 sandbox verification.
