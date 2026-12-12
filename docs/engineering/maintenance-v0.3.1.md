# Historical release audit — DozeDesk v0.3.1 naming migration

> Version-specific record. The subsequent v0.3.2 release introduced a patched Go toolchain; see [current architecture](dozedesk-architecture.md), [operations](../OPERATIONS.md) and [latest performance](performance.md). Original measurements below remain unchanged.

## Decisions and actual migration

The canonical GitHub repository, Go module, command, package directory, release asset names, native autostart labels, runtime data directory, UI copy and current documents use DozeDesk. Historical tags, original copyright and original measured evidence remain historical. The legacy /sleep and /status contracts, including the machine-readable service identifier, remain intentionally compatible. Signed generic templates contain no user secrets.

A plain install validates the old configuration, refuses conflicting state directories and active timers, stops the old service, moves state, installs the new service, performs the authenticated health check, and only then removes old executable/autostart entries. The old service is restored on migration failure when possible. This is not a disk transaction across power loss. For a manually interrupted migration, inspect both state directories and service registrations before retrying. Do not discard either config if the state is ambiguous.

On the M4 development host a real 0.3.0 installation was migrated to 0.3.1. Config SHA-256 matched byte-for-byte, and old CLI, state directory and launchd plist were removed; authenticated health passed with unchanged port, key and network endpoint. The original signed shortcut requests the same API. The disposable Windows CI migration rebuilt and installed the previous release, then passed new installer migration, byte comparison and cleanup. [CI evidence](https://github.com/yuanweize/DozeDesk/actions/runs/48954433634). An optional pre-existing administrator-installed Windows firewall rule may need owner-approved recreation for the new executable; the installer does not silently change global firewall rules.

## Review and fixes

- Revoke-vs-media-permission update: store permission override independently from device identity, never recreate the device record during permission edits. Revoked IDs cannot be revived by a stale permission write. Regression test added.
- Browser transport failure: render disconnected/reconnecting instead of falsely presenting a new pairing request.
- Install source script: do not override existing custom port unless explicitly supplied.
- Public installer: version-free canonical URL; explicit historic asset verification uses original filename. Do not downgrade an installed migrated system in place using an old installer; historical binaries do not understand new state names.
- Re-sign three public credential-free Apple shortcut templates; retain action name Screen Off because it describes its operation.
- Keep fixed allowlisted actions, host/subnet/origin validation, separate browser authorization, bounded inputs, device expiry, and no shell endpoint.
- No new control features in this maintenance release.

## Validation boundary

The prior real browser test and physical resource baseline remain labeled with their original versions. New resource samples are produced by scripts/benchmark-macos.py against the actual installed 0.3.1 worker. No display sleep, media playback change or audio mutation is required by that benchmark. CPU percent is an instantaneous snapshot, not an all-day average. Physical footprint, RSS and ZIP size are different metrics. Windows runner audio endpoint, monitor hardware and iPhone physical confirmation remain unverified where unavailable.

See [future roadmap](../ROADMAP.md), [resource data](../evidence/dozedesk-v0.3.1-resources.json), and [current support matrix](../DOZEDESK.md).

## Measured resources — actual installed 0.3.1

Apple M4 Mac mini, macOS 27.0.1, same-host private LAN HTTP. Two full socket-activation cycles with 12 warm authenticated health requests each, five actual remote-state reads, one 15-minute timer scheduled and cancelled. No physical display or audio mutation.

| Metric | Measured |
| --- | ---: |
| Idle worker count | 0 |
| Binary size | 9,357,138 bytes (8.92 MiB) |
| Cold health requests | 35.350 / 28.302 ms |
| Warm health median per cycle | 0.300 / 0.579 ms |
| Health worker physical footprint | 6,241 / 6,257 KiB (6.09 / 6.11 MiB) |
| Health worker RSS | 14,352 KiB |
| Full remote state median | 288.543 ms |
| Remote worker physical footprint | 7,377 KiB (7.20 MiB) |
| Remote worker RSS | 15,440 KiB |
| Timer pending physical footprint | 7,457 KiB (7.28 MiB) |
| Timer pending RSS | 15,568 KiB |
| CPU snapshots (health / remote / timer) | 0.0% / 0.3% / 0.0% |
| Observed idle exits | 19.609 / 20.291 / 20.570 s |
| Final idle worker count | 0 |

![Measured physical footprint](resources-v0.3.1.svg)

The v0.2.0 health-only worker used 5,937–6,001 KiB physical footprint on the same host, compared with 6,241–6,257 KiB in 0.3.1. Roughly 4.7% higher based on the means of these two small samples, not a statistically controlled benchmark. No extra permanent app process is introduced. Cold and warm latency samples are same-host, not iPhone network round trips. macOS launchd and kernel socket costs are not measured; zero refers to dedicated application workers, not zero OS overhead. AppleScript native volume query subprocess costs are not captured by a worker-only footprint snapshot. CPU samples are instantaneous; no battery or all-day CPU claim. Timer keeps the same worker active only while pending.

Raw data: [JSON](../evidence/dozedesk-v0.3.1-resources.json). The version-specific sample was captured on an installed v0.3.1 M4 Mac. For fresh measurements of the current installed version, see [performance](performance.md); the benchmark script generates a separate versioned JSON file.
