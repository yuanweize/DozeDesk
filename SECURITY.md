# Security policy

DozeDesk is intended for trusted private networks. Never expose the HTTP port to the public internet. See [the security model](docs/SECURITY.md).

## Supported versions

The latest regular 0.x release receives fixes (current baseline v0.3.2, Go 1.26.12). Older releases are historical and may be unsupported. Use the permanent installer to receive the latest patched build. See [build security audit](docs/engineering/security-v0.3.2.md) and [device revocation](docs/SECURITY.md#permissions-and-revocation).

## Report a vulnerability

Use [GitHub private vulnerability reporting](https://github.com/yuanweize/DozeDesk/security/advisories/new) when available. Do not post tokens, personalized shortcuts, local addresses, or exploitable details in public issues. Include version, affected platform, a minimal redacted reproduction and impact. There is no guaranteed response SLA.
