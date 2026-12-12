# DozeDesk 0.3.2 — security maintenance and final build audit

[Current architecture](dozedesk-architecture.md) · [Performance summary](performance.md) · [Acceptance matrix](TESTING.md).

No new control capabilities. 0.3.2 supersedes the naming/maintenance release 0.3.1.

## Findings and remediation

The initial final-review scan used the development machine's existing Go 1.26.5 and govulncheck 1.11.0. It reported 22 reachable standard-library advisories, including HTTP server/client and template issues; 0 required-module-only vulnerabilities. These are conservative static call-graph results, not proof that every reported flaw is exploitable through this local-only application. Native CI for 0.3.1 used Go 1.26.11, which was also behind the latest security patch.

Go 1.26.12 was released on 2026-12-08 and contains further security fixes. See the [official Go release history](https://go.dev/doc/devel/release#go1.26.12). The project now recommends that exact toolchain in go.mod, uses it for production CI/release builds, and gates all three native platforms on govulncheck 1.11.0. No user system-wide Go installation is changed. The Go 1.23 job checks source compatibility with GOTOOLCHAIN=local; unsupported old toolchains are not recommended for deployed binaries.

A local Go 1.26.12 reachable scan returned **No vulnerabilities found**. See actual CI logs for each native platform and the release build. This is a point-in-time known-vulnerability scan, not a penetration test or a guarantee of absence of unknown vulnerabilities.

The original 0.3.1 audit and measurements remain historical; do not relabel them as 0.3.2. The security release retains the same app API and settings. Existing users should use the permanent installer to receive the rebuilt binary. Historical releases remain for traceability, not recommended for deployment.

## Post-build measurement of the actual installed 0.3.2 binary

Same M4 Mac and benchmark script as the 0.3.1 audit. Two cold activation cycles, 24 warm health requests, five full state reads and a schedule/cancel test. Toolchain verified from the installed executable as go1.26.12.

| Metric | Measured |
| --- | ---: |
| Idle dedicated workers (initial/final) | 0 / 0 |
| Binary size | 9,390,610 bytes (8.96 MiB) |
| Cold health requests | 45.624 / 30.759 ms |
| Warm health median | 0.465 / 0.457 ms |
| Health worker physical footprint | 6,481 / 6,321 KiB (mean 6.25 MiB) |
| Full remote state median | 327.892 ms |
| Remote worker physical footprint | 7,649 KiB (7.47 MiB) |
| Timer pending physical footprint | 7,729 KiB (7.55 MiB) |
| CPU snapshots (health / remote / timer) | 0.0% / 0.4% / 0.0% |
| Observed idle exits | 19.997 / 20.090 / 20.364 s |

![Latest measured footprint](resources-v0.3.2.svg)

[Raw measurements](../evidence/dozedesk-v0.3.2-resources.json). These small same-host samples are not a controlled performance comparison or all-day CPU measurement. No physical panel or audio mutation was executed. No new runtime service. The actual build increased by 33,472 bytes compared with the development machine's 0.3.1 binary. This evidence was added after the release tag; the tag remains immutable.
