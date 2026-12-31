# Phase 00 requirement traceability

## Phase 07 frontend mapping (2026-12-29)

The [screen inventory](../frontend/SCREEN_INVENTORY.md), [screen/API matrix](../frontend/SCREEN_API_MATRIX.md) and [screen/permission matrix](../frontend/SCREEN_PERMISSION_MATRIX.md) map the existing Phase 03–06 offline API features to one portal and a separate public website. Account and organization screens relate to FR-001–013/064; asset/assessment/finding screens to FR-019–039; genuine ML/analyst decision presentation to FR-040–048; remediation/reassessment/verification screens to FR-049–058. Dashboard/report/export/audit aggregation awaits Phase 08. Real ML inference and active-scan sandbox FR-065/066 remain unverified. [Phase 07 tests](../testing/PHASE_07_TEST_REPORT.md) passed static/build and backend regressions, while authenticated browser acceptance remains pending. No controlling XLSX FR/TC status was changed by this mapping.

**Status: REQUIRES_REVISION for authoritative alignment.** Source discovery is complete, but approval and implementation verification are not. Source: [later XLSX master](https://docs.google.com/spreadsheets/d/1pYF9rwT7G2uxjzez5TAR1n542U-ursnB/edit), modified 2026-11-26; [draft SRS](https://drive.google.com/file/d/11tt6OYojUOj5iCaBv9zludSrrK_uS96R/view), version 1.0. A [native Sheet copy](https://docs.google.com/spreadsheets/d/1374ukYM04XQo5HxvMWy4kya9H6wSF2NjTTV5c2oilKY/edit) is older; controlling version has not been confirmed. The source document's internal project identity is VulnSight/CYB-09 despite its `DragonAltar` filename.

**Phase 02 update (2026-12-27):** The owner selected the November 26 XLSX as the controlling baseline in the Phase 02A/02B instruction. Its title and 66 FR rows were fetched and checked. The historical paragraph above records the earlier Phase 00 state; source selection is now resolved. The draft SRS remains draft, FR rows remain `PLANNED`, and TC rows remain `NOT TESTED`. The [database decision register](../database/DATABASE_DECISION_REGISTER.md) and [data dictionary](../database/DATA_DICTIONARY.md) map the implemented schema to relevant FR groups without claiming functional verification.

The XLSX contains PROB-01–04, STK-01–04, NEED-01–10, FR-001–066, DES-01–11 and TC-001–066. All 66 FR rows and 11 design rows say `PLANNED`; all 66 TC rows say `NOT TESTED`. A master row is a requirement record, not proof of owner approval, implemented code, or passed acceptance. The SRS is explicitly **Draft**. The local review documents' `TRACEABILITY_PENDING` claims are outdated as source-discovery claims but their unapproved design status remains valid.

| Need / FR group | Master design / test link | Local design evidence | Application evidence at audit | Status |
|---|---|---|---|---|
| NEED-05: FR-001–007 account/auth | DES-01 / TC-001–007 | Proposed identity/session tables and authorization matrix | No auth route | PLANNED; NOT TESTED |
| NEED-06: FR-008–013, FR-064 organization/RBAC/isolation | DES-02 / matching TC IDs | Proposed tenant FKs and RLS design | No enforcement | PLANNED; NOT TESTED |
| NEED-07: FR-014–018 dashboard | DES-03 / TC-014–018 | Proposed reporting concepts | Portal starter page | PLANNED; NOT TESTED |
| NEED-09: FR-019–026, FR-065–066 target/assessment/sandbox | DES-04, DES-11 / matching TC IDs | Proposed workflow and assessment policy | No route or active job | PLANNED; NOT TESTED |
| NEED-01: FR-027–035 finding | DES-05 / TC-027–035 | Proposed normalization, ERD and SQL | No importer/finding API | PLANNED; NOT TESTED |
| NEED-02: FR-036–039 risk | DES-06 / TC-036–039 | Proposed risk tables and factors | No risk calculation | PLANNED; NOT TESTED |
| NEED-03: FR-040–048 priority/ML/analyst | DES-07 / TC-040–048 | Proposed inference contract and separate decision table | Modified ML prototype only; no Go integration or analyst path | PLANNED; NOT TESTED |
| NEED-04: FR-049–058 remediation/reassessment/verification | DES-08 / TC-049–058 | Proposed state machine and SQL relationships | No business route | PLANNED; NOT TESTED |
| NEED-08: FR-059–061 reporting | DES-09 / TC-059–061 | Proposed report design | No report/export | PLANNED; NOT TESTED |
| NEED-10: FR-062–063 audit | DES-10 / TC-062–063 | Proposed audit table/policy | No audit writer/view | PLANNED; NOT TESTED |

The SRS workflow matches the master's broad sequence: assessment, finding, risk/context, P1–P4 recommendation, analyst validation, remediation, reassessment and verified closure or reopening. Differences requiring review: the master marks FR-065–066 sandbox as MUST while the SRS limits work to authorized test environments; the exact assessment execution mode is unspecified. The master records `FR-044` confidence only **if supported** by a model; none may be fabricated. `FR-061` export is COULD, so report export format is not fixed by this audit. The master does not provide measurable recovery, performance or security nonfunctional acceptance thresholds.

**Traceability work for owner review:** confirm controlling master copy and revision, identify approvers, compare every proposed ADR/design against FR wording, define measurable acceptance and test cases, then record implementation and executed TC evidence. Until then, do not reclassify a master row as VERIFIED or ACCEPTED.

## Phase 01.1 source comparison

On 2026-12-27, the connected Drive text extraction of the later XLSX (modified 2026-11-26) and the native Sheet (modified 2026-10-06) was byte-for-byte identical as extracted text: the same nine table sections, 10 NEED rows, 66 FR rows, 11 DES rows, and 66 TC rows. The Phase 02 relevant organization/role/tenant rows (`FR-008`–`FR-013`, `FR-064`), target/assessment and sandbox rows (`FR-019`–`FR-026`, `FR-065`–`FR-066`), and finding, remediation and verification rows (`FR-027`–`FR-035`, `FR-049`–`FR-058`) therefore show no wording difference in this extraction. This comparison does not inspect spreadsheet formulas, formatting, comments, hidden content, or approval history. The owner must still select the controlling version and approve unresolved identity, relationship, authorization, and lifecycle decisions before Phase 02 domain schema work. Every FR remains `PLANNED`; no TC was marked passed.
