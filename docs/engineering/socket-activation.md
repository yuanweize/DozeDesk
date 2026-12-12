# Runtime lifecycle and socket activation

**Current baseline: DozeDesk v0.4.0.** [System architecture](dozedesk-architecture.md) · [Measured resources](performance.md) · [Historical ADR](../history/adr-002-v0.2.0.md)

## macOS: no idle application worker

The per-user LaunchAgent `eu.hktse.dozedesk` owns one exact IPv4 socket per configured endpoint. It launches the installed CLI with `serve-activated` when a connection arrives. The worker obtains the descriptors through Apple's public `launch_activate_socket()` API via the pinned purego FFI bridge, checks their addresses against the configuration and owns only its copies. launchd retains the original sockets.

- `RunAtLoad=false`; `KeepAlive.PathState` is true only while the local `timer.pending` file exists. `ThrottleInterval=2`.
- One worker serves pairing assets, browser control, legacy display requests, and the timer. No extra web server or timer daemon.
- Activated HTTP keep-alives are disabled; the connection tracker counts live connections. Idle exit occurs after 20 seconds without a live connection **and** without a pending/executing timer or active software-dimming lease. Shutdown drains accepted requests for up to 12 seconds.
- A visible browser refreshes state every 15 seconds. Backgrounded pages stop polling; the grace period then allows exit if no timer or dim is active. A phone disconnect does not cancel a timer.
- While a timer is pending the same worker checks once per second; launchd can restart it if the process dies. After completion/cancellation the idle policy resumes.

```mermaid
stateDiagram-v2
    [*] --> Listening
    Listening --> Active: inbound connection or pending timer
    Active --> TimerPending: schedule
    TimerPending --> Active: cancel or claim and execute
    TimerPending --> TimerPending: worker restart, persisted state
    Active --> Dimming: apply software dim
    Dimming --> Active: restore / table invalidated
    Active --> Listening: no connections, timer or dim for 20 s
```

Zero means no dedicated DozeDesk worker, not zero memory or CPU in launchd/kernel. Even unauthenticated connections can cause activation before rejection. A timer does not prevent OS sleep, and cannot wake a powered-off machine.

## Conditional software-dimming lease (v0.4.0)

On the tested macOS 27 host, color tables revert when the process that owns the dim exits. The worker therefore retains an in-memory lease only while its verified software dim is active. After normal idle timeout, it rechecks the table at most every three seconds. Restoration, a changed table/connection or unavailable/asleep display releases the lease. No separate process, launchd PathState, power assertion, auto-replay or permanent background collector is introduced. Actual brightness persisted 22 seconds without requests and worker exit was verified after restoration. [Engineering evidence](brightness-v0.4.0.md).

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

See [validation matrix](TESTING.md) for actual CI results and [performance](performance.md) for v0.3.2 measurements. For the original Python/Go resident comparison and the v0.2.0 design rationale, consult the [historical record](../history/adr-002-v0.2.0.md).
