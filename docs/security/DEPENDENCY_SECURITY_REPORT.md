# Phase 01.1 dependency security report

**Status: critical advisory REMEDIATED in both frontend lockfiles; npm audit now reports zero advisories.** Evidence was collected on 2026-12-27 (Asia/Jakarta). This is a dependency audit result, not a claim that the full application is security verified.

## Finding and applicability

- Advisory: [GHSA-ghv9-86vm-4v8m / CVE-2026-137199](https://github.com/advisories/GHSA-ghv9-86vm-4v8m), critical, Windows batch-file command injection. Related `cross-spawn` advisories in the same installed version include [GHSA-w3gc-668g-rf8f](https://github.com/advisories/GHSA-w3gc-668g-rf8f) (patched at 7.1.1) and GHSA-m6qr-m48x-3xhh. The highest minimum needed across these reports is 7.1.1; version 7.1.2 was selected within ESLint's accepted `^7.0.6` range.
- Initial installed and locked version: `cross-spawn@7.0.6` in both website and portal. Dependency path: application `devDependencies` → `eslint@9.39.5` → `cross-spawn@7.0.6`. `cross-spawn` is transitive and marked `dev: true` in both lockfiles. `npm audit --omit=dev` on the initial portal tree returned zero production advisories; full `npm audit` returned 8 (7 moderate, 1 critical) in each app.
- The advisory's described exploit path uses Windows `cmd.exe` and batch files. The observed host and production container builds are Linux, and this package is in lint/development tooling, so the specific Windows path is not exercised in the demonstrated runtime. A Windows developer or CI job using affected `cross-spawn` with untrusted command or argument input could still be exposed; therefore the lockfile was updated rather than treating the advisory as automatically not applicable.

## Remediation and root cause of the earlier blocker

- Host npm is `12.2.3`, Node `v26.15.1`, and `npm config get allow-remote` returned `none`. The earlier `npm audit fix --package-lock-only` failed with `EALLOWREMOTE` while trying to fetch `@tailwindcss/oxide-wasm32-wasi` from a normal npm registry tarball URL. This matches [npm CLI issue #9800](https://github.com/npm/cli/issues/9800) for npm 12 and registry tarballs with bundled dependencies. It was a lockfile-update tool behavior, not evidence that the `cross-spawn` patch was unavailable.
- `npx --yes npm@11 update cross-spawn --package-lock-only --ignore-scripts` updated only the locked `cross-spawn` version to **7.1.2** and added bundled Tailwind metadata. `npx --yes npm@11 audit fix --package-lock-only --ignore-scripts` then updated compatible transitive lint dependencies to remove seven moderate advisories. No direct `package.json` dependency version or application runtime dependency was changed, and no `--force` or audit suppression was used. The nested `minimatch` major version changed as part of the lint dependency remediation; the direct toolchain versions stayed within their existing ranges.
- Both `npm ci` runs on host npm 12 succeeded after the lockfile change, followed by `npm audit --audit-level=moderate` (exit 0, zero advisories), lint and production build (all exit 0). The Node 22 Alpine Docker builds also completed `npm ci` and reported zero advisories. This demonstrates reproducible lockfile installation in both tested environments.

## Remaining limits

The advisories are resolved as of the recorded audit, but dependency feeds can change. ESLint 9 itself emitted a deprecation notice; this is a maintenance item, not an active advisory in the final audit. No Windows execution test or independent exploit reproduction was performed. Full application authentication, authorization and domain security remain outside Phase 01.1.
