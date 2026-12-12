# Performance and resource footprint

**Latest measured v0.4.2 resource sample (historical build).** Apple M4 Mac mini, macOS 27.0.1. After the native external-writer test and passive idle interval: 12.4M physical footprint, 18,768 KiB RSS, 0.0% instantaneous CPU, 9,622,978-byte binary. No pending timer. Samples are not controlled before/after workload comparisons.

The same single worker is retained after a native gamma write to protect external display settings. The idle ticker stops after a quiescent interval, timer waiting blocks without a pending timer, and Go releases unused heap once. No periodic GC or extra process.

### Gamma comparison microbenchmark

1024 entries per RGB channel, three runs on Apple M4, Go 1.26.12. This measures a narrow algorithm, not total process footprint.

| Implementation | Median ns/op | B/op | Allocations/op |
| --- | ---: | ---: | ---: |
| Allocate reference scaled table | 5,587 | 12,288 | 3 |
| In-place comparison | 4,354 | 0 | 0 |

Approximately 22% lower median comparison time; native table reads also use one contiguous allocation and a single journal parse per query. All physical effects and ownership guards remain unchanged.

[Raw resource and benchmark data](../evidence/dozedesk-v0.4.2-resources.json) · [Shared display ADR](brightness-v0.4.1.md).

## Historical v0.4.1 sample

**v0.4.1 passive-session measurement (historical).** Apple M4 Mac mini, macOS 27.0.1. After real external-writer and custom-preset tests, the single passive gamma worker measured 13.0M physical footprint and 22,592 KiB RSS. A later passive sample measured 13.1M physical footprint and 0.0% instantaneous CPU. Binary: 9,474,146 bytes. These are individual samples, not controlled workload or all-day averages. The worker is retained after a native gamma write to prevent macOS resetting external adjustments on process exit. Read-only/hardware-only sessions retain idle exit.

[Raw v0.4.1 resource evidence](../evidence/dozedesk-v0.4.1-resources.json) · [Shared display ADR](brightness-v0.4.1.md)

## Historical v0.4.0 sample

**v0.4.0, Go 1.26.12 (historical).** M4 Mac mini, macOS 27.0.1. Actual full-state worker with CoreGraphics fallback and same-value audio verification: 8,129 KiB (7.94 MiB) physical footprint, 17,440 KiB RSS, 0.4% instantaneous CPU, 9,457,250-byte binary. Brightness persisted without phone requests and worker exit after restoration passed separately. This is a single resource sample, not a repeat of the older latency benchmark.

[Raw v0.4.0 resource sample](../evidence/dozedesk-v0.4.0-resources.json) · [Actual brightness evidence](../evidence/dozedesk-v0.4.0-brightness.json)

## Historical controlled samples — v0.3.2

The following previously collected multi-cycle results remain version-specific. Do not relabel them as newer-version measurements.

![Actual v0.3.2 worker physical footprint](resources-v0.3.2.svg)

| Metric | Actual v0.3.2 |
| --- | ---: |
| Idle dedicated workers, before / after | 0 / 0 |
| Binary size | 9,390,610 bytes (8.96 MiB) |
| Cold health requests | 30.759–45.624 ms |
| Warm health median (two cycles) | 0.457 / 0.465 ms |
| Health worker physical footprint (mean of two) | 6.25 MiB |
| Full remote state median (five reads) | 327.892 ms |
| Full remote worker footprint | 7.47 MiB |
| Pending timer worker footprint | 7.55 MiB |
| CPU snapshots (health / remote / timer) | 0.0% / 0.4% / 0.0% |
| Observed idle exits | 19.997–20.364 s |

## What changes with the workload?

A legacy health request starts a small worker. Full state reads invoke the OS audio/brightness adapters and have a higher latency. When the panel is visible, polling every 15 seconds normally keeps the same worker active. Since v0.4.2, once the panel stops polling and no pending timer or native gamma session exists, the worker exits. A pending timer or gamma session intentionally keeps one worker active; no second process or persistent WebSocket is required.

## Reproduce

On an installed and paired-capable Mac with no active timer, prior gamma writes in the current worker session, or other remote client using the panel:

```bash
python3 scripts/benchmark-macos.py
```

The benchmark uses a temporary device grant, measures two cold cycles, 24 warm requests, five full-state queries and one schedule/cancel cycle. It revokes its test device and does not execute actual display sleep or change audio. It requires Python only for measurement, not for normal DozeDesk operation. The script writes a versioned JSON evidence file.

## Interpretation and limitations

Physical footprint and RSS are different accounting metrics. Zero dedicated workers excludes launchd/kernel listener costs. CPU samples are instantaneous, not all-day averages. Short-lived native adapter subprocess costs are not captured by a worker-only footprint sample. Binary size is not resident memory. The same-host samples do not demonstrate mobile latency, battery life, thermal behavior or endurance. Windows resident footprint and real hardware DDC performance have not yet been measured.

## Evidence history

| Version / experiment | Raw data and report |
| --- | --- |
| v0.4.2 locale and passive optimization | [Raw sample](../evidence/dozedesk-v0.4.2-resources.json) |
| v0.4.1 shared display | [Raw sample](../evidence/dozedesk-v0.4.1-resources.json) |
| v0.4.0 viewing modes and software dim | [Resource sample](../evidence/dozedesk-v0.4.0-resources.json), [brightness ADR](brightness-v0.4.0.md) |
| v0.3.2 security build | [JSON](../evidence/dozedesk-v0.3.2-resources.json), [security build audit](security-v0.3.2.md) |
| v0.3.1 naming migration | [JSON](../evidence/dozedesk-v0.3.1-resources.json), [maintenance audit](maintenance-v0.3.1.md) |
| v0.3.0 browser smoke | [JSON](../evidence/dozedesk-browser-macos.json), [test matrix](TESTING.md) |
| v0.2.0 activation | [JSON](../evidence/activation-macos.json), [historical ADR](../history/adr-002-v0.2.0.md) |
| Initial Python and Go resident baseline | [JSON](../evidence/resident-baseline.json), [historical ADR](../history/adr-002-v0.2.0.md) |

Keep the original samples and their limitations intact. Do not silently relabel old measurements as current results. Older versioned reports remain historical snapshots.
