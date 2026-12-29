# Phase 03A authorization matrix

## Phase 06 offline workflow (owner approval 2026-12-29)

DEC-P06-01–04 activate the remediation/reassessment/verification keys below. Every operation checks active tenant membership and exact task/finding ownership; Developer and custom-role reads require **current** assignment. All mutations are non-delegable. `remediation.evidence.read` is a new non-delegable key granted only to canonical Security Analyst and Developer, and Developer retrieval additionally requires current task assignment. Administrator and custom roles cannot download private evidence. An Analyst who performed remediation cannot verify that task through another role. Manual P1–P4 Analyst decision qualifies for task assignment without ML.

| Permission | Administrator | Security Analyst | Developer | Custom | Resource condition |
|---|---|---|---|---|---|
| remediation.assign | — | ✓ | — | — | Same-tenant finding and active Developer; priority exists; reassignment before submission with reason |
| remediation.read | — | ✓ | assigned | assigned | Current task assignment for Developer/custom; status/notes/evidence metadata only |
| remediation.progress.update / remediation.note.add / remediation.evidence.add | — | — | assigned | — | Current assignee; approved transitions or append-only note/private file |
| remediation.evidence.read | — | ✓ | assigned | — | Exact task and tenant; digest checked before attachment download |
| reassessment.create / verification.decide | — | ✓ | — | — | Approved offline scope, exact finding/task/latest submission and evidence; no self-verification |
| reassessment.read | — | ✓ | assigned | assigned | Relevant covered task only |
| finding.close / finding.reopen | — | ✓ | — | — | All required latest submissions passed / new same-identity occurrence; reason/history |

See [Phase 06 decisions](../reviews/PHASE_06_DECISION_REGISTER.md) and [verification design](../architecture/VERIFICATION_DESIGN.md). FR-065/066 remain unverified; active scanning is disabled.

## Phase 05 owner-approved additions (2026-12-29)

The owner approved new non-delegable mutations in DEC-P05-03, 05, 07 and 12. They are seeded only for Security Analyst; all require active tenant membership, server-verified finding/asset ownership and an audit record. Reads reuse `target.read`, `finding.read`, `finding.history.read` and `prediction.read`; Developer and custom-role reads remain assigned-resource scoped. Administrator receives no Analyst mutation privilege. These additions do not grant real ML inference while Phase 05H waits for the model team.

| Permission key | A | S | D/custom | Scope and resource condition | Requirement |
|---|---|---|---|---|---|
| asset.context.update | — | ✓ | — | Own organization asset; justification/source; immutable before/after history | FR-037, FR-064 |
| finding.context.update | — | ✓ | — | Own organization finding; approved evidence source and time; no original scanner overwrite | FR-036–039, FR-064 |
| finding.severity.update | — | ✓ | — | Own organization finding; separate Analyst severity with justification/history | FR-036–039, FR-064 |
| priority.manual | — | ✓ | — | Own organization finding; P1–P4 and mandatory reason, no fabricated prediction | FR-046–048 owner fallback, FR-064 |

**2026-12-28 final owner decision and follow-up:** FR-011 is resolved by organization-owned custom roles alongside three protected system roles; FR-012 remains separate assignment management. The owner then approved delegation of operational **read-only** permissions subject to both tenant and assigned-task scope. This supersedes the fixed-role restriction and the historical conflict text below. See [decision register](SECURITY_DECISION_REGISTER.md).

**Status: Phase 03A COMPLETE; Phase 03 authentication and role management implemented.** Source: owner's Phase 03A approval prompt and four attached policy images, received 2026-12-28; reconciled with the controlling Requirements Master XLSX in the project root. This is owner approval only, not lecturer approval or functional verification. The historical proposal in docs/06-security/AUTHORIZATION_MATRIX.md is superseded where it differs.

A = Administrator, S = Security Analyst, D = Developer. ✓ = allowed, — = denied, T = assigned task or required related context, Self = own account. Every tenant operation requires active user, active membership, server-validated organization, permission and resource condition. Every unspecified permission is denied. Phase 03–06 approved offline keys have API routes. Real prediction requests remain unavailable until Phase 05H.

| Permission key / operation | A | S | D | Tenant and resource condition | Requirement |
|---|---|---|---|---|---|
| session.login | ✓ | ✓ | ✓ | Registered active user; valid credentials | FR-001 |
| session.logout | ✓ | ✓ | ✓ | Own active session | FR-002 |
| password.reset.request | Self | Self | Self | Generic response; verified email flow | FR-003 |
| password.reset.complete | Self | Self | Self | Valid single-use token; own account | FR-004 |
| profile.read | Self | Self | Self | Own account only | FR-006 |
| profile.update | Self | Self | Self | Own permitted fields only; fields await UI/API design | FR-007 |
| password.change | Self | Self | Self | Own authenticated account | FR-005 |
| organization.read | ✓ | ✓ | ✓ | Active membership in selected organization | FR-008, FR-064 |
| member.read | ✓ | — | — | Own organization membership directory | FR-009, FR-013 |
| member.update | ✓ | — | — | Own organization membership fields; no global user suspension | FR-009, FR-013 |
| member.remove | ✓ | — | — | Own organization; cannot remove last active Administrator | FR-009, FR-013 |
| member.invite | ✓ | — | — | Own organization; email and role bound to invitation | FR-010 |
| member.role.assign | ✓ | — | — | Own organization; no self-change or last-admin removal | FR-012–013 |
| member.suspend | ✓ | — | — | Own organization; no last-admin suspension | FR-009, FR-013 |
| member.reactivate | ✓ | — | — | Own organization membership only; global account status unchanged | FR-009, FR-013 |
| role.list/read/create/update/permissions.update/archive | ✓ | — | — | Own organization; details in FR-011 matrix below | FR-011 |
| dashboard.read | ✓ | ✓ | T | Own organization; Developer sees assigned-work aggregates only | FR-014–018 |
| target.read | — | ✓ | T | Own organization; Developer only context of assigned task | FR-020 |
| scope.approve | ✓ | — | — | Own organization, draft scope, different creator, owner/representative evidence, current validity | FR-023, FR-065–066 |
| scope.revoke | ✓ | — | — | Own approved scope only; history retained | FR-023, FR-065–066 |
| target.create | — | ✓ | — | Own authorized organization/scope | FR-019 |
| target.update | — | ✓ | — | Own authorized target/scope | FR-021 |
| target.archive | — | ✓ | — | Own target; preserve history | FR-022 |
| assessment.create | — | ✓ | — | Own authorized target/scope; execution still disabled | FR-023, FR-065–066 |
| assessment.import | — | ✓ | — | Own authorized assessment/target | FR-027–028 |
| finding.read | — | ✓ | T | Own organization; Developer only assigned-task finding | FR-029–032, FR-064 |
| finding.update | — | ✓ | — | Own authorized finding and allowed fields | FR-033 |
| finding.history.read | — | ✓ | T | Own finding; Developer only assigned-task history | FR-034–035 |
| risk.assess | — | ✓ | — | Own authorized finding | FR-036–039 |
| prediction.request | — | ✓ | — | Own authorized finding; model inference remains separate | FR-040–042 |
| prediction.read | — | ✓ | T | Own finding; Developer only assigned-task recommendation | FR-043–045 |
| priority.accept | — | ✓ | — | Own authorized finding; analyst decision separate from model output | FR-046 |
| priority.override | — | ✓ | — | Own authorized finding; reason required | FR-047–048 |
| remediation.assign | — | ✓ | — | Own finding; assignee active in same organization | FR-049 |
| remediation.read | — | ✓ | T | Own organization; Developer assigned tasks only | FR-049–053 |
| remediation.progress.update | — | — | T | Assigned task; permitted progress fields only | FR-050 |
| remediation.note.add | — | — | T | Assigned task; note history preserved | FR-051 |
| remediation.evidence.add | — | — | T | Assigned task and private evidence | FR-052 |
| remediation.evidence.read | — | ✓ | T | Exact authorized task; custom role denied file bytes | FR-052–053, FR-064 |
| reassessment.create | — | ✓ | — | Own authorized remediated finding | FR-054–055 |
| reassessment.read | — | ✓ | T | Developer only relevant assigned-task result | FR-055 |
| verification.decide | — | ✓ | — | Own authorized finding and evidence/coverage | FR-056 |
| finding.reopen | — | ✓ | — | Own authorized finding; failed verification and lifecycle rules | FR-057 |
| finding.close | — | ✓ | — | Own authorized finding; successful verification and lifecycle rules | FR-058 |
| report.read | ✓ | ✓ | — | Own organization | FR-059–060 |
| audit.read | ✓ | limited | — | Own organization; Analyst event subset requires later policy | FR-062–063 |

Administrator is organization-scoped, cannot use Analyst-only business permissions, and cannot access another organization without valid membership. Three system roles remain protected; additional custom roles may exist only within their owning organization. No public registration is approved. Login, profile and password operations must not infer authorization from client-supplied role or organization.

## Phase 04 scope and asset permission mapping

The owner's DEC-P04-04/08 explicitly adds `scope.approve` and `scope.revoke` as tenant-scoped, non-delegable Administrator governance permissions. They authorize review and revocation of offline scope evidence only; they do not grant target mutation, import, assessment execution or finding modification. An Administrator cannot approve a scope they created, and approved status requires evidence reference, authorizing party and a current validity window. Security Analyst prepares scopes under `target.create`. Asset create/update/archive use `target.create`/`target.update`/`target.archive` because assets are the target inventory parent; asset reads use `target.read`. No new broad Administrator operational visibility is inferred. Developer and custom-role reads under `target.read` or `finding.read` additionally require a matching assigned remediation task. `assessment.create` and `assessment.import` remain Analyst-only. `finding.update` in Phase 04 only appends note/description separately from scanner data. Tests must deny cross-tenant approval, self-approval, inactive membership, unauthorized import, custom mutation and unassigned reads. FR-065/066 remain unverified while scanner execution/sandbox isolation are absent.

## Owner-approved role operations (FR-011 and FR-012)

All nine operations below are reserved to an active Administrator member of the selected organization, are **non-delegable** to custom roles, and must emit audit events. System-defined roles and the global permission catalogue are immutable through these operations. Positive and negative cases below were exercised by `TestPhase03Security` where an endpoint exists; future business-module keys remain design contracts.

| Permission key | Scope and ownership condition | Delegation / system-role rule | FR | Positive test | Negative test |
|---|---|---|---|---|---|
| role.list | Own organization; show system roles and its custom roles | Non-delegable; read-only system entries | 011 | Admin lists own roles | Other tenant role absent |
| role.read | Own organization or system role details | Non-delegable; system grants read-only | 011 | Admin reads own role/grants | Foreign custom role denied |
| role.create | New custom role owned by selected organization | Non-delegable; approved delegable grants only; no admin-equivalent role | 011 | Admin creates own custom role | Analyst create denied |
| role.update | Active custom role owned by organization | Non-delegable; name/description only; system role immutable | 011 | Admin renames own role | System/foreign role update denied |
| role.permissions.update | Active custom role owned by organization | Non-delegable; allowlist and separation-of-duties checks; no own effective privilege change | 011, 013 | Admin updates approved grants | Non-delegable/conflicting grant denied |
| role.archive | Own active custom role with no active assignments | Non-delegable; system role immutable; preserve history | 011 | Admin archives unused role | Assigned/system role archive denied |
| role.assignment.read | Own organization memberships and roles | Non-delegable; do not reveal foreign assignments | 012 | Admin views own assignments | Foreign assignment denied |
| role.assignment.create | Active member and active own/system role in selected organization | Non-delegable; no self role change; protect last Administrator | 012–013 | Admin assigns own custom role | Foreign/archived/self-escalating role denied |
| role.assignment.revoke | Existing own-organization assignment | Non-delegable; no self role change or last Administrator removal; preserve history | 012–013 | Admin revokes custom assignment | Last Administrator revoke denied |

Replacing an assignment is an authorized revoke then create sequence with audit and request-time permission revalidation. Role management history is an organization-scoped read of append-only role events. It must include created, grant-changed, archived and assignment events without exposing another tenant.

## Delegation gate

The owner explicitly forbids custom delegation of global administration, permission-catalog modification, administrator provisioning outside approved workflows, cross-organization access, security-control bypass, audit-history modification, and all role/permission administration. The nine role keys above are non-delegable. Self-service session, password and profile actions are bound to the authenticated subject and are not custom-role grants. Administrator member-management and audit access remain canonical Administrator-only under the prior approved role directions.

**Explicit delegable allowlist:** dashboard.read, target.read, finding.read, finding.history.read, prediction.read, remediation.read, reassessment.read. Every custom-role use of these keys is restricted to the selected tenant **and** resources linked to tasks assigned to that member. Assigned-work dashboard aggregates obey the same filter. A member with no assigned task sees no operational data through a custom role. No write, decision, verification, closure, organization-wide report or audit permission is delegable. Canonical system-role grants retain their separately approved scopes. A read-only custom role cannot combine conflicting write/verification permissions; effective permissions must still be checked across all assignments, and later changes to the allowlist require a new approval. This is the owner's explicit answer in this conversation on 2026-12-28.

## Historical FR-011 conflict (resolved in design by the final owner decision)

The original fixed-role proposal could only assign roles under FR-012. The final owner decision authorizes tenant-owned custom roles, satisfying the distinct FR-011 role-management operation without changing the master. This section records why the prior gate existed; the owner then resolved the delegation gate with the explicit read-only allowlist above.
