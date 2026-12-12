# DozeDesk documentation

Current released baseline: **v0.4.3**. Documentation on main includes post-release measurements and editorial improvements. Previously published ZIPs and tags are immutable snapshots; consult this index on GitHub for the maintained guides. The current release adds CLI localization, private media IPC and native ARM64 Windows verification; historical records are retained for engineering traceability, not current installation instructions.

## Users

| Document | Purpose |
| --- | --- |
| [Quick start](../README.md#quick-start) | Permanent one-command installers |
| [中文使用说明](README.zh-CN.md) | 完整中文安装、使用与维护指南 |
| [Capabilities](DOZEDESK.md) | Supported functions and platform limitations |
| [iPhone setup](IOS.md) | Browser pairing, Control Center and optional instant Screen Off |
| [Optional media integration](MEDIA.md) | Private IINA/mpv socket and capability limits |
| [Languages and localization](LOCALIZATION.md) | Automatic selection, 16 supported locales, contribution workflow |
| [Operations](OPERATIONS.md) | CLI, upgrade/migration, diagnosis and uninstall |
| [Security and privacy](SECURITY.md) | Credentials, permissions and transport boundaries |

## Engineering

| Document | Purpose |
| --- | --- |
| [Current system architecture](engineering/dozedesk-architecture.md) | Components, data flow and native adapters |
| [Runtime lifecycle](engineering/socket-activation.md) | macOS launchd, pending timers, software-dimming session lease, Windows agent |
| [Brightness and scenes](engineering/brightness-v0.4.1.md) | Adapter design, real evidence and limitations |
| [Local API](API.md) | Routes, authorization, actions and errors |
| [Performance](engineering/performance.md) | Current measurements, methodology and evidence |
| [Testing and acceptance](engineering/TESTING.md) | Actual verification and remaining hardware tests |
| [Contributing](../CONTRIBUTING.md) | Development rules |
| [Roadmap](ROADMAP.md) | Deferred work, not implemented features |

## Historical records

- [Original v0.2.0 socket activation ADR](history/adr-002-v0.2.0.md)
- [v0.3.1 rename and maintenance audit](engineering/maintenance-v0.3.1.md)
- [v0.4.0 brightness ADR (superseded)](engineering/brightness-v0.4.0.md)
- [v0.3.2 security build audit](engineering/security-v0.3.2.md)
- [Changelog](../CHANGELOG.md)

Raw JSON evidence is under [evidence](evidence/). [Screenshots](screenshots/) include actual versioned v0.3.0, v0.3.5, v0.4.0, v0.4.1 v0.4.2 and v0.4.3 browser captures, with private host labels and visible panel URL redacted where applicable. Current release adds CLI languages, private player IPC and custom timers; historical resource samples retain their version labels. Versioned reports and measurements are not retroactively rewritten to suggest they tested a newer build.
