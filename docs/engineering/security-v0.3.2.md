# DozeDesk 0.3.2 — security maintenance and final build audit

No new control capabilities. 0.3.2 supersedes the naming/maintenance release 0.3.1.

## Findings and remediation

The initial final-review scan used the development machine's existing Go 1.26.5 and govulncheck 1.11.0. It reported 22 reachable standard-library advisories, including HTTP server/client and template issues; 0 required-module-only vulnerabilities. These are conservative static call-graph results, not proof that every reported flaw is exploitable through this local-only application. Native CI for 0.3.1 used Go 1.26.11, which was also behind the latest security patch.

Go 1.26.12 was released on 2026-12-08 and contains further security fixes. See the [official Go release history](https://go.dev/doc/devel/release#go1.26.12). The project now recommends that exact toolchain in go.mod, uses it for production CI/release builds, and gates all three native platforms on govulncheck 1.11.0. No user system-wide Go installation is changed. The Go 1.23 job checks source compatibility with GOTOOLCHAIN=local; unsupported old toolchains are not recommended for deployed binaries.

A local Go 1.26.12 reachable scan returned **No vulnerabilities found**. See actual CI logs for each native platform and the release build. This is a point-in-time known-vulnerability scan, not a penetration test or a guarantee of absence of unknown vulnerabilities.

The original 0.3.1 audit and measurements remain historical; do not relabel them as 0.3.2. The security release retains the same app API and settings. Existing users should use the permanent installer to receive the rebuilt binary. Historical releases remain for traceability, not recommended for deployment.
