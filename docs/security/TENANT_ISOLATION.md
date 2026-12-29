# Phase 03 tenant isolation

**Implemented foundation, 2026-12-28.** Every organization route authenticates the opaque session, checks active user and active membership for the selected UUID, then checks the current server-side permission grant. A foreign or inactive membership receives a nonrevealing 404; an active member lacking a grant receives 403; a missing or invalid session receives 401. Client role headers and organization claims have no authority.

Custom roles can receive only the seven approved operational read keys. Their data access is bounded by both organization and tasks assigned to the user. `AssignedFindingByID` demonstrates the repository pattern with tenant, finding and assignee predicates; integration tests use two synthetic organizations and positive/negative assignment cases. No Phase 04 business endpoint consumes these keys yet, so future endpoint authorization remains unverified. Every future business query must carry the same tenant and assignment predicates as applicable; composite foreign keys do not authorize reads.

RLS is disabled. The runtime role is non-owner and non-superuser, but no tenant session variable or partial policy was added to pooled connections. If RLS is introduced later, use transaction-local context and test connection reuse after commit, rollback and error; middleware checks remain necessary.
