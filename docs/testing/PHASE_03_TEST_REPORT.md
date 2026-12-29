# Phase 03 test report

**Executed 2026-12-28 in the current root checkout.** The integration suite used an isolated `postgres:17-alpine` container (server `17.12`) on loopback with tmpfs storage, a `vulnsight_phase03_test` database, distinct synthetic migration and runtime credentials, two synthetic organizations and synthetic accounts. It did not touch shared data. Tests use database names containing `phase03_test` and refuse other names. A second fresh disposable database verified provision before migration, Goose 1–7, repeated Goose no-op, and provision after migration. Final catalog query returned applied Goose version `7`, `34` domain tables at v7, and `f|f|f|f` for runtime SUPERUSER/CREATEDB/CREATEROLE/BYPASSRLS. Existing Phase 02 migration tests stay pinned to v5.

| Check | Actual outcome |
|---|---|
| `TEST_PHASE03_ADMIN_DSN=... TEST_PHASE03_RUNTIME_DSN=... GOCACHE=/tmp/vulnsight-go-cache go test ./... -count=1` in `apps/api` | PASS with PostgreSQL 17 integration enabled. The DSNs used only synthetic local passwords. |
| `GOCACHE=/tmp/vulnsight-go-cache go vet ./...` and `go build ./...` in `apps/api` | PASS. |
| `npm run lint` in `apps/portal` | PASS. |
| `NEXT_TELEMETRY_DISABLED=1 npm run build` on host | BLOCKED by Turbopack worker port binding (`Operation not permitted`), including with tool escalation. `.next` ownership was inspected and the old generated cache was replaced without chmod 777. |
| `docker build --network=host -t vulnsight-portal:phase03-verification apps/portal` | PASS; Next production compile, TypeScript and route generation completed inside Docker. |
| `docker compose --env-file /dev/null config --quiet` with six synthetic database variables | PASS. A bare config command without required variables correctly fails. |
| Local production portal image + isolated API smoke | PASS: unauthenticated root streamed login redirect marker; synthetic login 200; authenticated root rendered portal content; logout 200; subsequent root streamed login redirect marker. With Partial Prerendering, the root response status was 200 even when the dynamic segment redirected; protected content was absent. |
| Fresh isolated PostgreSQL 17 provision/migrate/provision and repeat migrate | PASS, Goose v1–7 and repeat no-op; no shared database modified. |
| OpenAPI YAML parse with PyYAML | PASS, OpenAPI 3.1.0 and 20 paths. |

## Security scenario evidence

`TestPhase03Security` covers the requested positive/negative cases using real PostgreSQL constraints separately from handler checks:

| Requested cases | Evidence and result |
|---|---|
| 1–3 valid login, wrong password, unknown account | PASS; generic 401 for wrong/unknown, valid cookie and `/auth/me` 200. |
| 4 suspended account | PASS; login and old session denied after synthetic account suspension. |
| 5–7 expired, revoked, logout | PASS; absolute expiry, idle expiry, direct revocation and logout invalidate session. |
| 8–9 unauthenticated and wrong role | PASS; 401 unauthenticated, 403 Analyst/Developer role administration. |
| 10–12 cross-organization, invalid membership, forged context | PASS; other organization 404, suspended membership loses access, forged headers/cookie rejected. |
| 13 privilege escalation | PASS; self-role change, system-role mutation, nondelegable grant and conflicting canonical role rejected. |
| 14 tenant repository | PASS; assigned finding resolves only with matching tenant and assignee; unassigned/cross-tenant NotFound. |
| 15–16 hash/log exposure | PASS; `/auth/me` excludes password hash; buffered HTTP logs exclude synthetic password and session token. |
| 17 rate limit | PASS; sixth failure in the configured 15-minute window returns 429. |
| 18 frontend protection | PASS local production-image smoke, including post-logout redirect. |
| 19 runtime database privilege | PASS; runtime is non-superuser/non-owner and cannot CREATE/ALTER or update permission catalog; no SELECT grant option. |
| 20 auth audit | PASS; login and role changes stored, with no plaintext password/token. |
| Additional FR-011/012 cases | PASS create/update/grant/assign/revoke/archive custom role; cross-tenant and archived assignment denied; system role immutable; role history present; last Administrator survives concurrent revoke attempts; revoked permission is denied on the next request. |
| Recovery/invitation | PASS synthetic local-mail delivery, reset/replay/expired reset, invitation acceptance/replay/expired invitation with expiry-attempt audit, password-change revocation. Real external mail delivery and mailbox ownership were not verified. |
| CSRF/cookies | PASS absent Origin is denied for mutation; session cookie HttpOnly and SameSite=Lax in loopback tests. Unit tests verify production rejects HTTP origin and HTTPS configuration sets a Secure cookie; no deployed TLS endpoint was exercised. |

Future business-module permission keys were seeded as authorization contracts but were not functionally tested because those modules do not exist. RLS is disabled and no pooled tenant-variable policy was claimed. No FR or TC in the master was marked VERIFIED or ACCEPTED.
