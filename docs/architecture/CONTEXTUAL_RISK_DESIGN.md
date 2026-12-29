# Contextual risk design — methodology v1

**Owner approval:** DEC-P05-01–11 in the Phase 05A final owner decisions, received 2026-12-29. Requirements FR-036–039 and FR-064 remain PLANNED in the unchanged November 26, 2026 Requirements Master; this is engineering implementation evidence, not formal acceptance.

## Inputs and evidence

The asset has nullable integer criticality 1–5 (VERY_LOW, LOW, MEDIUM, HIGH, CRITICAL) and exposure INTERNET, INTERNAL, ISOLATED or UNKNOWN. Existing assets remain criticality NULL and exposure UNKNOWN. Only Security Analyst can update context with reason/source; an immutable history row records before/after, actor and time. The API does not infer exposure from IP addresses.

Finding context evidence is append-only and tenant/finding bound. CVSS 3.0/3.1/4.0 base-only vectors are validated and scored with pinned `github.com/pandatix/go-cvss` v0.6.4 against the corresponding version. A supplied vector/score mismatch is rejected from new risk evidence; original scanner occurrence stays unchanged. A score without a vector requires declared version, source, reference, observed and verified time and is marked not vector-verified. No score/version is invented. Exploitability is CONFIRMED, NOT_OBSERVED or UNKNOWN; threat is ACTIVE, NOT_OBSERVED or UNKNOWN. Their source/reference/observation/verification are required. CISA KEV absence alone is never accepted as NOT_OBSERVED. Evidence older than 30 days (exploitability) or 7 days (threat) becomes unknown for a new calculation; historical evidence is retained. There is no automatic threat collection.

Analyst severity INFO/LOW/MEDIUM/HIGH/CRITICAL is separate append-only judgment with reason/actor/time. It does not modify scanner severity, CVSS or the risk calculation.

## Deterministic calculation

`CONTEXTUAL_RISK_WEIGHTED_V1`: `R = .40V + .25C + .15E + .10X + .10T`. V is validated or provenance-backed CVSS score 0–10; C=2×criticality; E=10/5/2 for INTERNET/INTERNAL/ISOLATED; X=10/0 for CONFIRMED/NOT_OBSERVED; T=10/0 for ACTIVE/NOT_OBSERVED. All five factors are mandatory. Any missing, unknown, invalid, expired or unsupported factor results in persisted `INSUFFICIENT_DATA` with NULL score/class and explicit reasons. No weights are redistributed.

The implementation stores CVSS tenths and integer weights. It computes the weighted sum in integers and rounds the final score to cents using round-half-up; this avoids binary floating-point classification drift. Rounded bands: LOW 0.00–3.99, MEDIUM 4.00–6.99, HIGH 7.00–8.99, CRITICAL 9.00–10.00. Owner fixtures: A 9.40 CRITICAL; B 4.25 MEDIUM; C INSUFFICIENT_DATA/NULL/NULL. The score is an owner-selected engineering policy measure, **not** calibrated exploitation probability and **not** P1–P4 priority. Exploitability and threat may share evidence, so correlation can double-count related intelligence; methodology changes require a new approved version.

Each immutable assessment stores organization/finding/actor/time, methodology, input snapshot with source references, normalized factors, weights, contributions, score/class/status and missing reasons. Factor rows separately preserve source/time and values. Later asset/evidence changes never rewrite history; current assessment reports whether new context/evidence or evidence expiry makes it outdated. Analysts can recalculate.

FIRST publishes the [CVSS v4.0 specification](https://www.first.org/cvss/specification-document); CVSS base scoring is distinct from this application's contextual risk formula. See [Phase 05 decision register](../reviews/PHASE_05_DECISION_REGISTER.md).
