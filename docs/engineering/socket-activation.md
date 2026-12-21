# Runtime lifecycle and socket activation

> The socket-activated launch configuration below is historical (through v0.4.3). The current macOS installer uses the [GUI-login worker](../OPERATIONS.md#macos-login-startup) with exact-address retry.

**Current baseline: DozeDesk v0.4.3.** [System architecture](dozedesk-architecture.md) · [Measured resources](performance.md) · [Historical ADR](../history/adr-002-v0.2.0.md)

## macOS: conditional zero-worker idle

The per-user LaunchAgent `eu.hktse.dozedesk` owns one exact IPv4 socket per configured endpoint. It launches the installed CLI with `serve-activated` when a connection arrives. The worker obtains the descriptors through Apple's public `launch_activate_socket()` API via the pinned purego FFI bridge, checks their addresses against the configuration and owns only its copies. launchd retains the original sockets.

- `RunAtLoad=false`; `KeepAlive.PathState` is true only while the local `timer.pending` file exists. `ThrottleInterval=2`.
- One worker serves pairing assets, browser control, legacy display requests, and the timer. No extra web server or timer daemon.
- Activated HTTP keep-alives are disabled; the connection tracker counts live connections. Idle exit occurs after 20 seconds without a live connection **and** without a pending/executing timer or software-dimming session lease. Shutdown drains accepted requests for up to 12 seconds.
- A visible browser refreshes state every 15 seconds. Backgrounded pages stop polling; the grace period then allows exit if no timer or software session is active. A phone disconnect does not cancel a timer.
- With no pending timer, the timer loop blocks on a coalescing schedule/cancel notification. While a timer is pending the same worker checks once per second; launchd can restart it if the process dies. After completion/cancellation the idle policy resumes.

```mermaid
stateDiagram-v2
    [*] --> Listening
    Listening --> Active: inbound connection or pending timer
    Active --> TimerPending: schedule
    TimerPending --> Active: cancel or claim and execute
    TimerPending --> TimerPending: worker restart, persisted state
    Active --> Dimming: apply software dim
    Dimming --> Dimming: external edit or restore; passive session retained
    Dimming --> Listening: explicit service stop / session end
    Active --> Listening: no connections, timer or software session for 20 s
```

Zero means no dedicated DozeDesk worker, not zero memory or CPU in launchd/kernel. Even unauthenticated connections can cause activation before rejection. A timer does not prevent OS sleep, and cannot wake a powered-off machine.

## Software-dimming session lease (v0.4.1)

A two-process test found that macOS 27 can reset a newer external gamma table when a previous writer exits, even though no DozeDesk read wrote anything. Retaining the process only while its own dim is active was therefore unsafe. After a native gamma write, the same worker remains passive until explicit service stop or session end. Reads report actual current ownership; they never reapply the old target. No extra daemon, gamma polling, launchd PathState, power assertion or boot replay. Since v0.4.2 the sticky session stops idle checks after its first quiescent interval and performs one Go heap compaction; it does not continuously force GC. Hardware-only and read-only sessions retain socket activation and ordinary idle exit. [Engineering report](brightness-v0.4.1.md).

## Windows: one interactive-session agent

The console CLI installs `dozedesk-agent.exe` under the user's AppData and registers `DozeDesk` in HKCU Run. Only that GUI-subsystem agent remains resident. It binds exact configured addresses; unavailable addresses are retried every five seconds. It shares the same API and timer implementation. This is not a Windows Service or socket activation. Display control requires an interactive signed-in desktop. An administrator may optionally create a scoped Private-network firewall rule; normal installation does not silently change firewall policy.

## Operations

macOS inspection without waking the worker:

```bash
launchctl print gui/$(id -u)/eu.hktse.dozedesk
```

Look at the top-level `state` and `pid`, not nested socket state. `dozedesk doctor` performs a real authenticated HTTP request and therefore starts the worker.

Exact configured IPs must be available at registration/login. Use a DHCP reservation; if an address changes, explicitly reconfigure (see [operations](../OPERATIONS.md)). Do not replace exact-address binding with a wildcard listener.

Native tests use a disposable loopback LaunchAgent, never the installed production service:

```bash
DOZEDESK_LAUNCHD_CI=1 go test ./internal/dozedesk -run '^TestNative(LaunchdIntegration|TimerRestart)$' -v -count=1
```

The test confirms repeated activation/exit and recovery after killing a test worker with a pending timer. Native display effects are mocked. Whole-system reboot, sleep/wake endurance and physical display behavior are distinct acceptance tests.

See [validation matrix](TESTING.md) for actual CI results and [performance](performance.md) for current and historical measurements. For the original Python/Go resident comparison and the v0.2.0 design rationale, consult the [historical record](../history/adr-002-v0.2.0.md).
