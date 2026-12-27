# Next.js frontend foundation — Phase 01

**Status:** static foundation only. Both apps retain their existing Next.js 16 App Router, TypeScript, React and Tailwind stack. The Phase 01 edit replaces the starter landing pages and metadata with truthful VulnSight copy and a minimal responsive layout. It removes network-fetched starter fonts so local builds do not depend on Google Fonts.

`apps/website` is public information. `apps/portal` displays an explicit foundation state with no fake metrics or available business actions. There is no login, protected route, API client, or business module yet. Portal access controls must be implemented with backend authorization in Phase 03 before operational data is shown. A future API URL setting must match the Compose host port `8083` for browser traffic; internal service traffic uses `http://api:8080`.

The local installed Next.js App Router guidance for layouts/pages and metadata was reviewed before changes. Phase 01 verification is `npm run lint` and `npm run build` in each app. No claim is made about mobile interaction testing beyond responsive markup and successful builds.
