# Phase 07 visual baseline

No pre-existing approved visual system was found in the repository. The owner-proposed enterprise SaaS direction in the Phase 07 prompt is adopted as the frontend baseline on 2026-12-29; this is an implementation direction, not external design approval.

| Token | Value | Use |
|---|---|---|
| Dark background | `#0B1120` | Dark shell |
| Dark surface | `#111827` | Dark cards/navigation |
| Primary | `#2563EB` | Primary action/focus |
| Accent | `#06B6D4` | Restrained highlight |
| Light background | `#F8FAFC` | Light shell |
| Muted text | `#94A3B8` | Dark secondary text |

Use system sans fallback because no source-controlled Inter/Geist font asset exists; avoid network font downloads in isolated builds. Type scale, spacing, radii, focus rings and state components are shared through CSS and portal presentation components. Severity, contextual risk, final P1–P4 priority, finding status and remediation task state have distinct text labels. Theme is an interface preference only, never an authorization claim.

Native controls, semantic landmarks and descriptive labels are preferred. Confirmation is required for archive, suspension, role revoke, scope approval/revocation, closure and reopening. No decorative hacker imagery or simulated operational numbers are part of the baseline.
