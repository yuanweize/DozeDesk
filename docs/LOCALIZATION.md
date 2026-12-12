# Localization

**Introduced in v0.4.2.** Both the pairing page and the remote panel use the same local language selection. The top-right selector is available before authorization. Auto follows the browser's ordered language preferences; regional variants match the supported base language, with zh-Hans/zh-Hant selected separately (TW/HK/MO → Traditional Chinese). Unsupported languages fall back to English. A manual selection is saved in browser localStorage when available; switching browser or clearing storage may reset it. Arabic uses right-to-left layout. If a catalog request fails, the interface falls back to English. No server-side user language setting is required.

| Code | Language | Native name |
| --- | --- | --- |
| en | English | English |
| zh-Hans | Simplified Chinese | 简体中文 |
| zh-Hant | Traditional Chinese | 繁體中文 |
| cs | Czech | Čeština |
| de | German | Deutsch |
| es | Spanish | Español |
| fr | French | Français |
| pt | Portuguese | Português |
| it | Italian | Italiano |
| ru | Russian | Русский |
| ja | Japanese | 日本語 |
| ko | Korean | 한국어 |
| ar | Arabic (RTL) | العربية |
| hi | Hindi | हिन्दी |
| pl | Polish | Polski |
| tr | Turkish | Türkçe |

The 16 catalogs each contain 137 messages at introduction. These are maintained translations, not a claim of native-speaker certification for every string. The CLI, native Apple action names, product and protocol identifiers, external player names, user data and original technical API diagnostics are not translated by this feature. Unknown server errors use a localized general message on non-English interfaces; exact errors remain available through the API. More languages are welcome.

## Design

Go embeds static assets with its existing embed.FS. Allowlisted same-origin locale paths are checked by the existing Host and subnet gate, including on pairing-only interfaces. The browser loads one selected JSON dictionary (English uses source text); the backend does not parse or retain the dictionaries as Go maps. No new Go or JavaScript dependency, translation API, analytics, persistent service or mandatory account. Static text is assigned to DOM text nodes/attributes without injecting translated HTML. Native calls, action IDs, permissions and device cookies remain language-independent.

## Add or revise translations

From a repository checkout, edit the pipe-delimited table at `scripts/i18n/messages.tsv` (English source messages, one column per locale). Keep non-empty values, placeholders and meaning consistent. New locales need a selector entry, exact server allowlist, and test coverage; use BCP 47 language tags. Do not put credentials, private URLs or device names into catalogs. Regenerate and validate:

```bash
python3 scripts/i18n/generate.py
python3 scripts/i18n/generate.py --check
go test ./...
node --check internal/dozedesk/assets/i18n.js
```

The generated JSON dictionaries are committed and embedded. CI checks catalog parity. Python and Node are developer-only tooling, not runtime requirements. For the actual mobile regression on an installed Mac with Chrome and Node, see [testing](engineering/TESTING.md).

## Evidence and screenshots

[Actual Chinese settings](screenshots/dozedesk-v0.4.2-zh-Hans-settings.png) · [Czech](screenshots/dozedesk-v0.4.2-cs-settings.png) · [Arabic RTL](screenshots/dozedesk-v0.4.2-ar-settings.png) · [Japanese](screenshots/dozedesk-v0.4.2-ja-settings.png). The browser test checked all 16 locales, 320/390 CSS px, persistence and fallback. Native iPhone browser/Shortcuts and independent native-speaker language review remain distinct acceptance tasks.

[Actual browser evidence](evidence/dozedesk-v0.4.2-ui.json) · [Capabilities](DOZEDESK.md) · [Security](SECURITY.md).
