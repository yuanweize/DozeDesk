# ADR-002 — macOS socket activation, measured resource use and validation

**Status:** accepted for macOS v0.2.0; Windows resident agent retained.
**Date:** 2026-12-12. Host: Apple M4 Mac mini, macOS 27.0.1.

## Problem and decision

ScreenOff is an infrequently used inbound HTTP endpoint, not a continuous computation. The first implementation was a 59-line Python HTTP server, launched persistently by a LaunchAgent. Go v0.1.0 added a distributable cross-platform CLI, pairing, QR, signed iOS shortcuts, authentication and hardening. The new Go binary is larger on disk, but neither a larger binary nor a smaller source file determines resident memory.

On macOS use the system's launchd socket activation. Retain the same Go program, protocol, API key and configured endpoint; no extra helper, polling loop, Python runtime process or daemon. On Windows retain a single native agent in the signed-in desktop. Avoid claiming Windows SCM or Task Scheduler is an equivalent transparent TCP socket activator.

## Measured baseline

Captured via ps, vmmap -summary and file size inspection before migration (see [raw baseline](../evidence/resident-baseline.json)).

| Metric | Python resident | Go resident v0.1.0 |
|---|---:|---:|
| Own code/binary size | about 2 KiB (59 lines) | 8.7 MiB |
| Resident worker processes | 1 | 1 |
| CPU snapshot | 0.0% | 0.0% |
| RSS | 2,560 KiB | 4,688 KiB |
| Physical footprint | 13.7 MiB reported | 5,937 KiB |
| Peak footprint | 16.8 MiB reported | 5,953 KiB |
| Cumulative CPU time | 4.17 s | 0.06 s |
| Process uptime | 6:23:23 | 5:31:17 |

The Python file size excludes the existing interpreter and libraries. RSS counts resident pages and is not synonymous with macOS physical footprint (which accounts for memory resources differently). Unequal request histories/uptime mean this is not a controlled language benchmark. No claim that Go is inherently faster, greener or lower memory than Python.

![Measured physical footprint](memory-footprint.svg)

## Implementation

- launchd LaunchAgent `Sockets`: one exact IPv4 socket per configured endpoint. `RunAtLoad=false`, `KeepAlive=false`, throttle 2 seconds.
- Darwin `launch_activate_socket()` is the documented system API. A pinned purego FFI bridge calls libSystem without a separate executable or cgo build dependency, keeping all four release architectures cross-buildable.
- Validate the received listening socket address/port matches configuration, take ownership of duplicated descriptors and preserve launchd's originals.
- HTTP worker handles existing authenticated `/status`, POST-only `/sleep`, and time-limited pairing assets. Keep-alives disabled on activated workers; connection-state tracking prevents idle shutdown during a live request.
- When no connections remain for 20 seconds, gracefully shut down the worker (12-second drain bound); launchd holds sockets for future requests.
- Windows continues the same fixed native monitor-power action, user autostart and authentication.
- Update preserves token and selected address; wait for prior socket to be released, then replace binary/plist; on bootstrap or health-check failure restore previous config, binary and registration. The first on-host migration hit bootstrap error 5; old service recovered and a separate socket registration probe passed. Waiting for the old listener to release resolved the migration.

## Real activation measurements

[Raw activation evidence (JSON)](../evidence/activation-macos.json): two actual launchd cycles using authenticated GET /status, eight concurrent requests per cycle; no physical screen action.

| Measurement | Cycle 1 | Cycle 2 |
|---|---:|---:|
| Cold request | 42.53 ms | 37.19 ms |
| Concurrent warm range | 0.90–2.13 ms | 1.16–1.81 ms |
| Worker physical footprint | 5,937 KiB | 6,001 KiB |
| Idle-exit observation | 20.709 s | 20.714 s |
| Idle worker PID | None | None |
| Worker exit | 0 | 0 |

![Measured HTTP latency](activation-latency.svg)

Two distinct workers were observed. On idle the application has no process; launchd and the kernel still retain listener resources. The existing LAN configuration was byte-identical across update. The duplicate legacy Python agent was subsequently unloaded and its launch plist archived; code and config retained as a reversible fallback. No change to system display/system sleep timers.

## Tests and verification boundaries

- Go unit tests: request authorization, source subnet, Host/Origin checks, route/method restrictions, QR pairing expiry, shortcut structure, rate limit, idle connection tracking and inherited listener idle exit.
- Actual macOS integration test: temporary separate launchd job on loopback; two launches and normal idle exits. Does not execute a display command. Opt-in with `SCREENOFF_LAUNCHD_CI=1 go test ./internal/screenoff -run '^TestNativeLaunchdIntegration$' -v -count=1`.
- Local production installation: real auth status and activation test; no user display interruption. The authenticated POST path is exercised with a mocked native sleep call. Actual iPhone display behavior still needs physical acceptance.
- Windows workflow: actual Windows hosted VM can resolve the native Win32 API, build console/hidden agent, install HKCU autostart, check authenticated LAN endpoint, reject unauthorized sleep and uninstall. Does not broadcast a monitor power message to a CI host. Workflow configured, not run without an authorized GitHub remote.
- Cross-build and Go vet/race checks do not prove physical monitor behavior. No virtual runner can establish real external monitor power or driver compatibility.

## Alternatives considered

| Alternative | Benefit | Rejection/trade-off |
|---|---|---|
| Original Python resident | tiny source, works with installed Python | interpreter dependency and idle process |
| Go resident | one cross-platform agent, easy binary distribution | unnecessary resident process on macOS |
| Python + launchd | tiny script and on-demand execution | interpreter availability; does not eliminate need to package cross-platform pairing/CLI |
| Swift macOS-only | native SDK, compact dynamic binary, excellent macOS integration | second full implementation for Windows and duplicated HTTP/QR/shortcut logic |
| SSH | existing remote shell can run pmset | broader capability than a narrowly scoped display endpoint |
| launchd + Go | reuse OS sockets; no idle worker; same protocol | Darwin FFI bridge and socket registration lifecycle need validation |

## Limitations and operations

- Exact-address listener registration requires the private address to be available. DHCP address change or unavailable interface at login can cause registration failure; reserve the IP in the router and run install if needed. No wildcard listener on public/other interfaces.
- Fixed idle timeout is 20 seconds, not a hard deadline during active requests. Local benchmark not a phone/WAN latency guarantee.
- LAN HTTP remains unencrypted; use only trusted networks. Tailscale optional. No public forwarding.
- The display command requests sleep; it does not verify physical panel state. Remote mouse or media players can wake the display.
- Windows physical device acceptance, iPhone end-to-end import and reboot/network-change endurance are pending.
- Diagnostic status calls activate the worker by design. Use launchctl print without an HTTP request to observe idle state.

## References

- Apple, [launch_activate_socket](https://developer.apple.com/documentation/xpc/launch_activate_socket)
- Apple, [Creating Launch Daemons and Agents](https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html)
- GitHub, [GitHub-hosted runners reference](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) (standard runners free on public repositories; private repository plan/usage applies).
