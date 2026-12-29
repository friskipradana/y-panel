# Changelog

Semua perubahan penting pada Reneo dicatat di berkas ini.

## [1.93.18] - 2026-12-29

Add KVM clipboard synchronization and management.

### Fitur baru
- **ui:** Add KVM clipboard synchronization and management ([`d484645`](https://github.com/friskipradana/y-panel/commit/d484645))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.17...v1.93.18

## [1.93.17] - 2026-12-29

Support DBX MCP proxy (/dbx/mcp) and dbx-mcp-server API token login.

### Fitur baru
- **dbx:** Support DBX MCP proxy (/dbx/mcp) and dbx-mcp-server API token login ([`d08662d`](https://github.com/friskipradana/y-panel/commit/d08662d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.16...v1.93.17

## [1.93.16] - 2026-12-29

Implement proxy for DBX MCP endpoint.

### Fitur baru
- **api:** Implement proxy for DBX MCP endpoint ([`7bdb740`](https://github.com/friskipradana/y-panel/commit/7bdb740))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.15...v1.93.16

## [1.93.15] - 2026-12-29

Auto-grant CREATEDB to panel PostgreSQL role and update runtime DB labels.

### Perbaikan
- **database:** Auto-grant CREATEDB to panel PostgreSQL role and update runtime DB labels ([`69c0a17`](https://github.com/friskipradana/y-panel/commit/69c0a17))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.14...v1.93.15

## [1.93.14] - 2026-12-25

Implement sqlite viewer window.

### Fitur baru
- **ui:** Implement sqlite viewer window ([`0f054b2`](https://github.com/friskipradana/y-panel/commit/0f054b2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.13...v1.93.14

## [1.93.13] - 2026-12-25

Add ability to open terminal from project rows.

### Fitur baru
- **projects:** Add ability to open terminal from project rows ([`041e4b2`](https://github.com/friskipradana/y-panel/commit/041e4b2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.12...v1.93.13

## [1.93.12] - 2026-12-25

Optimize terminal performance and connection reliability.

### Peningkatan
- **terminal:** Optimize terminal performance and connection reliability ([`b309be2`](https://github.com/friskipradana/y-panel/commit/b309be2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.11...v1.93.12

## [1.93.11] - 2026-12-24

Improve WAHA dashboard domain management.

### Fitur baru
- **ui:** Improve WAHA dashboard domain management ([`57fb6f9`](https://github.com/friskipradana/y-panel/commit/57fb6f9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.10...v1.93.11

## [1.93.10] - 2026-12-12

Update terminal selection and pointer event styles.

### Peningkatan
- **ui:** Update terminal selection and pointer event styles ([`8a9485c`](https://github.com/friskipradana/y-panel/commit/8a9485c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.9...v1.93.10

## [1.93.9] - 2026-12-12

Improve terminal mobile experience and text selection.

### Fitur baru
- **ui:** Improve terminal mobile experience and text selection ([`c6bacca`](https://github.com/friskipradana/y-panel/commit/c6bacca))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.8...v1.93.9

## [1.93.8] - 2026-12-08

2 perubahan, utamanya search, sort and filter container rows by the database's own name, not just the technical container name.

### Perbaikan
- **docker:** Search, sort and filter container rows by the database's own name, not just the technical container name ([`0b10ec5`](https://github.com/friskipradana/y-panel/commit/0b10ec5))
- **search:** Clear results immediately when the search box is emptied, instead of waiting out the debounce ([`f80518f`](https://github.com/friskipradana/y-panel/commit/f80518f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.7...v1.93.8

## [1.93.7] - 2026-12-08

Correct PostgreSQL 18+ volume mount, health-check new containers before reporting success, and show the database's own name in the Docker window.

### Perbaikan
- **database:** Correct PostgreSQL 18+ volume mount, health-check new containers before reporting success, and show the database's own name in the Docker window ([`fa3fc55`](https://github.com/friskipradana/y-panel/commit/fa3fc55))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.6...v1.93.7

## [1.93.6] - 2026-12-08

Surface why the on-disk PostgreSQL major version check could not confirm a safe revert.

### Perbaikan
- **database:** Surface why the on-disk PostgreSQL major version check could not confirm a safe revert ([`c434961`](https://github.com/friskipradana/y-panel/commit/c434961))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.5...v1.93.6

## [1.93.5] - 2026-12-08

Allow reverting to the version the data on disk actually matches, even after a stale upgrade record.

### Perbaikan
- **database:** Allow reverting to the version the data on disk actually matches, even after a stale upgrade record ([`fbca05c`](https://github.com/friskipradana/y-panel/commit/fbca05c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.4...v1.93.5

## [1.93.4] - 2026-12-08

Prevent unsafe major version upgrades and improve upgrade reliability.

### Fitur baru
- **userdb:** Prevent unsafe major version upgrades and improve upgrade reliability ([`1074ae5`](https://github.com/friskipradana/y-panel/commit/1074ae5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.3...v1.93.4

## [1.93.3] - 2026-12-08

3 perubahan, utamanya allow custom database versions.

### Fitur baru
- **database:** Allow custom database versions ([`ee084f1`](https://github.com/friskipradana/y-panel/commit/ee084f1))

### Peningkatan
- **database:** Update supported engine versions ([`3ac78f9`](https://github.com/friskipradana/y-panel/commit/3ac78f9))

### Pemeliharaan
- **docs:** Regenerate doc_knowledge.json ([`5634f48`](https://github.com/friskipradana/y-panel/commit/5634f48))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.2...v1.93.3

## [1.93.2] - 2026-12-04

Inline panel and app SVG icons at build time, bypass auth for /icons/, and cache icons in service worker.

### Performa
- **desktop:** Inline panel and app SVG icons at build time, bypass auth for /icons/, and cache icons in service worker ([`80f9a9c`](https://github.com/friskipradana/y-panel/commit/80f9a9c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.1...v1.93.2

## [1.93.1] - 2026-12-01

Fix /inbox/{id}/read ID parsing, stop limit=1 cache collision, deduplicate IMAP sync, and polish inbox UI.

### Perbaikan
- **email:** Fix /inbox/{id}/read ID parsing, stop limit=1 cache collision, deduplicate IMAP sync, and polish inbox UI ([`e343981`](https://github.com/friskipradana/y-panel/commit/e343981))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.93.0...v1.93.1

## [1.93.0] - 2026-11-29

Add desktop app folders with drag-to-group, popover launcher, and server sync.

### Fitur baru
- **desktop:** Add desktop app folders with drag-to-group, popover launcher, and server sync ([`3bdef88`](https://github.com/friskipradana/y-panel/commit/3bdef88))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.92.0...v1.93.0

## [1.92.0] - 2026-11-29

3 perubahan, utamanya sync desktop/dock preferences to server, add dock size option, harden CI/CD & release scripts.

### Fitur baru
- **panel,ci:** Sync desktop/dock preferences to server, add dock size option, harden CI/CD & release scripts ([`6b246b4`](https://github.com/friskipradana/y-panel/commit/6b246b4))

### Perbaikan
- **panel,system:** Replace undefined docker tokens & glow, fix focus rings, cache slow VM sensors and bound collector shutdown ([`319a8ce`](https://github.com/friskipradana/y-panel/commit/319a8ce))

### Pemeliharaan
- **antislop:** Drop banner comments and em dashes, type auth errors, keyboard focus on menu items, stop studio scheduler on shutdown ([`8121a96`](https://github.com/friskipradana/y-panel/commit/8121a96))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.91.0...v1.92.0

## [1.91.0] - 2026-11-28

The window is called Dokumentasi & Artikel, and generated guides carry a screenshot of the feature.

### Fitur baru
- **docs:** The window is called Dokumentasi & Artikel, and generated guides carry a screenshot of the feature ([`4ab07d3`](https://github.com/friskipradana/y-panel/commit/4ab07d3))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.90.0...v1.91.0

## [1.90.0] - 2026-11-28

2 perubahan, utamanya documentation is written from Reneo's real screen texts, with a feature coverage view and a better reader.

### Fitur baru
- **docs:** Documentation is written from Reneo's real screen texts, with a feature coverage view and a better reader ([`d4b4809`](https://github.com/friskipradana/y-panel/commit/d4b4809))

### Perbaikan
- **database:** A new install failed both ways, because the migrations and the agent bootstrap altered tables only the other one makes ([`da693f9`](https://github.com/friskipradana/y-panel/commit/da693f9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.89.0...v1.90.0

## [1.89.0] - 2026-11-28

2 perubahan, utamanya attach pictures to AI prompts, pick and edit elements in the preview, and a visual article editor.

### Fitur baru
- **studio,docs:** Attach pictures to AI prompts, pick and edit elements in the preview, and a visual article editor ([`0455c79`](https://github.com/friskipradana/y-panel/commit/0455c79))

### Perbaikan
- **shutdown:** Eliminate Server.Close hang and slow docker CLI probes in CI ([`a19db47`](https://github.com/friskipradana/y-panel/commit/a19db47))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.105...v1.89.0

## [1.88.105] - 2026-11-28

Pages-only UI, Docker-style actions & tunnel domain modal, fix delete, move schedules to Docs.

### Perbaikan
- **studio:** Pages-only UI, Docker-style actions & tunnel domain modal, fix delete, move schedules to Docs ([`20e8394`](https://github.com/friskipradana/y-panel/commit/20e8394))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.104...v1.88.105

## [1.88.104] - 2026-11-28

Separate documentation vs article post types and add built-in AI generator.

### Fitur baru
- **docs:** Separate documentation vs article post types and add built-in AI generator ([`03f80d7`](https://github.com/friskipradana/y-panel/commit/03f80d7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.103...v1.88.104

## [1.88.103] - 2026-11-28

Unrestricted HTML/CSS/JS Lovable page builder and Reneo-specific scheduled articles.

### Fitur baru
- **studio:** Unrestricted HTML/CSS/JS Lovable page builder and Reneo-specific scheduled articles ([`27dc3fa`](https://github.com/friskipradana/y-panel/commit/27dc3fa))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.102...v1.88.103

## [1.88.102] - 2026-11-28

Upgrade Page Studio to Lovable-style live chat builder and add scheduled auto-article & Reneo docs enricher.

### Fitur baru
- **studio:** Upgrade Page Studio to Lovable-style live chat builder and add scheduled auto-article & Reneo docs enricher ([`3cf8695`](https://github.com/friskipradana/y-panel/commit/3cf8695))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.101...v1.88.102

## [1.88.101] - 2026-11-28

Streamline cleanup toolbar to design system, align checkboxes, and add column sorting.

### Perbaikan
- **files:** Streamline cleanup toolbar to design system, align checkboxes, and add column sorting ([`65edb1d`](https://github.com/friskipradana/y-panel/commit/65edb1d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.100...v1.88.101

## [1.88.100] - 2026-11-27

Compact file manager toolbar and add junk file detector with selective and bulk cleanup.

### Fitur baru
- **files:** Compact file manager toolbar and add junk file detector with selective and bulk cleanup ([`93ace7f`](https://github.com/friskipradana/y-panel/commit/93ace7f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.99...v1.88.100

## [1.88.99] - 2026-11-26

Add Page Studio window with AI landing page & docs generator, instant /p/:slug publish, and Docs window sync.

### Fitur baru
- **studio:** Add Page Studio window with AI landing page & docs generator, instant /p/:slug publish, and Docs window sync ([`e3c477f`](https://github.com/friskipradana/y-panel/commit/e3c477f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.98...v1.88.99

## [1.88.98] - 2026-11-26

Harden AI JSON parsing and upgrade AI draft modal and checklist editor.

### Perbaikan
- **devdesk:** Harden AI JSON parsing and upgrade AI draft modal and checklist editor ([`fd3af9d`](https://github.com/friskipradana/y-panel/commit/fd3af9d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.97...v1.88.98

## [1.88.97] - 2026-11-26

Sync widget viewport, scale window positions, 1-click Docker static IP, AI latency/hints, and modularize large UI files.

### Fitur baru
- **panel:** Sync widget viewport, scale window positions, 1-click Docker static IP, AI latency/hints, and modularize large UI files ([`962626f`](https://github.com/friskipradana/y-panel/commit/962626f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.96...v1.88.97

## [1.88.96] - 2026-11-25

Scale and anchor desktop widget positions responsively across viewport resizes.

### Perbaikan
- **widgets:** Scale and anchor desktop widget positions responsively across viewport resizes ([`bd082e1`](https://github.com/friskipradana/y-panel/commit/bd082e1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.95...v1.88.96

## [1.88.95] - 2026-11-25

Set stream:false and parse SSE data: responses for routers like 9router.

### Perbaikan
- **ai:** Set stream:false and parse SSE data: responses for routers like 9router ([`2a4a45f`](https://github.com/friskipradana/y-panel/commit/2a4a45f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.94...v1.88.95

## [1.88.94] - 2026-11-25

Add permanent Static IPv4 assignment with reneo-static network and 1-click auto-assign.

### Fitur baru
- **docker:** Add permanent Static IPv4 assignment with reneo-static network and 1-click auto-assign ([`d8ce606`](https://github.com/friskipradana/y-panel/commit/d8ce606))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.93...v1.88.94

## [1.88.93] - 2026-11-25

Allow superadmin host volume mounts and validate before removing container on redeploy.

### Perbaikan
- **docker:** Allow superadmin host volume mounts and validate before removing container on redeploy ([`a1d1f64`](https://github.com/friskipradana/y-panel/commit/a1d1f64))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.92...v1.88.93

## [1.88.92] - 2026-11-25

Return clear 422 provider error messages and humanize HTTP/HTTPS mismatch.

### Perbaikan
- **ai:** Return clear 422 provider error messages and humanize HTTP/HTTPS mismatch ([`41697e7`](https://github.com/friskipradana/y-panel/commit/41697e7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.91...v1.88.92

## [1.88.91] - 2026-11-25

Proxy root /websockify and /websockify-audio WebSocket streams for jlesage GUI audio workers.

### Perbaikan
- **proxy:** Proxy root /websockify and /websockify-audio WebSocket streams for jlesage GUI audio workers ([`5b2e854`](https://github.com/friskipradana/y-panel/commit/5b2e854))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.90...v1.88.91

## [1.88.90] - 2026-11-25

Add live AI model listing & field order, update Ctrl+K palette, share Panel PostgreSQL for official apps, and add DBX/Adminer access to Settings > Database Reneo.

### Fitur baru
- **ai,db:** Add live AI model listing & field order, update Ctrl+K palette, share Panel PostgreSQL for official apps, and add DBX/Adminer access to Settings > Database Reneo ([`abf48ce`](https://github.com/friskipradana/y-panel/commit/abf48ce))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.89...v1.88.90

## [1.88.89] - 2026-11-25

Fix proxy audio/AudioWorklet/WebSocket, add Desktop PiP, auto-hide app toolbar, Fit-to-Content, and ActionMenu iframe close.

### Perbaikan
- **apps:** Fix proxy audio/AudioWorklet/WebSocket, add Desktop PiP, auto-hide app toolbar, Fit-to-Content, and ActionMenu iframe close ([`e38f1e5`](https://github.com/friskipradana/y-panel/commit/e38f1e5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.88...v1.88.89

## [1.88.88] - 2026-11-25

Add AI integration settings, Dev Desk quotations/invoices/checklists, public token URLs, and App Catalog entry.

### Fitur baru
- **devdesk:** Add AI integration settings, Dev Desk quotations/invoices/checklists, public token URLs, and App Catalog entry ([`308316a`](https://github.com/friskipradana/y-panel/commit/308316a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.87...v1.88.88

## [1.88.87] - 2026-11-25

Resolve all undefined CSS tokens, scss-hex, a11y, and hardcoded-text warnings.

### Perbaikan
- **ui:** Resolve all undefined CSS tokens, scss-hex, a11y, and hardcoded-text warnings ([`f0bf3a4`](https://github.com/friskipradana/y-panel/commit/f0bf3a4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.86...v1.88.87

## [1.88.86] - 2026-11-25

Discard negative/overflowed Ookla bandwidth samples and clamp gauge display.

### Perbaikan
- **speedtest:** Discard negative/overflowed Ookla bandwidth samples and clamp gauge display ([`c8d03fd`](https://github.com/friskipradana/y-panel/commit/c8d03fd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.85...v1.88.86

## [1.88.85] - 2026-11-25

Use native single-line docker-topbar and ListTable across Services, Uptime, Backups, and Kubernetes.

### Perbaikan
- **ui:** Use native single-line docker-topbar and ListTable across Services, Uptime, Backups, and Kubernetes ([`2e29b0b`](https://github.com/friskipradana/y-panel/commit/2e29b0b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.84...v1.88.85

## [1.88.84] - 2026-11-25

Align Kubernetes, Backups, Uptime, Services, Hardening, and Webhook views with Reneo design system.

### Peningkatan
- **ui:** Align Kubernetes, Backups, Uptime, Services, Hardening, and Webhook views with Reneo design system ([`55b18be`](https://github.com/friskipradana/y-panel/commit/55b18be))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.83...v1.88.84

## [1.88.83] - 2026-11-25

Add host security hardening (SSH keys, Fail2Ban ban/unban, failed SSH logins, OS updates) in Firewall window.

### Fitur baru
- Add host security hardening (SSH keys, Fail2Ban ban/unban, failed SSH logins, OS updates) in Firewall window ([`82782e2`](https://github.com/friskipradana/y-panel/commit/82782e2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.82...v1.88.83

## [1.88.82] - 2026-11-25

Add Cron & Systemd manager window and K8s pod xterm shell, Helm manager, PVC, CronJob & metrics.

### Fitur baru
- Add Cron & Systemd manager window and K8s pod xterm shell, Helm manager, PVC, CronJob & metrics ([`4a80b15`](https://github.com/friskipradana/y-panel/commit/4a80b15))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.81...v1.88.82

## [1.88.81] - 2026-11-25

Add Git webhook auto-deploy, Uptime & SSL monitor, and Docker volume/panel config backups.

### Fitur baru
- Add Git webhook auto-deploy, Uptime & SSL monitor, and Docker volume/panel config backups ([`597467a`](https://github.com/friskipradana/y-panel/commit/597467a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.80...v1.88.81

## [1.88.80] - 2026-11-25

Simplify tool registration and method hint logic.

### Peningkatan
- **mcp:** Simplify tool registration and method hint logic ([`58b0120`](https://github.com/friskipradana/y-panel/commit/58b0120))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.79...v1.88.80

## [1.88.79] - 2026-11-25

Add K8s live pod logs, events, MCP tools, auto-build project deploy, and scheduled S3/local backup & restore.

### Fitur baru
- Add K8s live pod logs, events, MCP tools, auto-build project deploy, and scheduled S3/local backup & restore ([`1b03b07`](https://github.com/friskipradana/y-panel/commit/1b03b07))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.78...v1.88.79

## [1.88.78] - 2026-11-25

Add Kubernetes and K3s cluster manager window with Projects deploy and Cloudflare Tunnel integration.

### Fitur baru
- Add Kubernetes and K3s cluster manager window with Projects deploy and Cloudflare Tunnel integration ([`e808491`](https://github.com/friskipradana/y-panel/commit/e808491))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.77...v1.88.78

## [1.88.77] - 2026-11-24

Isolate multi-database sessions with /dbx/<key>/ prefix and per-key cookies/storage across DBX, Adminer, and WhoDB.

### Fitur baru
- Isolate multi-database sessions with /dbx/<key>/ prefix and per-key cookies/storage across DBX, Adminer, and WhoDB ([`d384d84`](https://github.com/friskipradana/y-panel/commit/d384d84))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.76...v1.88.77

## [1.88.76] - 2026-11-24

Catch sw.js fetch rejections, limit SW caching to static assets, and auto-recover stale lazy window chunks.

### Perbaikan
- Catch sw.js fetch rejections, limit SW caching to static assets, and auto-recover stale lazy window chunks ([`b6f84bf`](https://github.com/friskipradana/y-panel/commit/b6f84bf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.75...v1.88.76

## [1.88.75] - 2026-11-24

Prefer panel.<mainDomain> in license reminder links and speed up initial page boot.

### Perbaikan
- Prefer panel.<mainDomain> in license reminder links and speed up initial page boot ([`9e11c62`](https://github.com/friskipradana/y-panel/commit/9e11c62))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.74...v1.88.75

## [1.88.74] - 2026-11-24

Patch only existing GraphQL Login variable keys to prevent unknown field error.

### Perbaikan
- **whodb:** Patch only existing GraphQL Login variable keys to prevent unknown field error ([`400d815`](https://github.com/friskipradana/y-panel/commit/400d815))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.73...v1.88.74

## [1.88.73] - 2026-11-24

Fix app license reminder checkout/invoice URLs and add one-time idempotent resend on deploy.

### Perbaikan
- **billing:** Fix app license reminder checkout/invoice URLs and add one-time idempotent resend on deploy ([`16e571b`](https://github.com/friskipradana/y-panel/commit/16e571b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.72...v1.88.73

## [1.88.72] - 2026-11-24

Auto-connect WhoDB via CSP-safe same-origin shim with server-side credential injection.

### Perbaikan
- **whodb:** Auto-connect WhoDB via CSP-safe same-origin shim with server-side credential injection ([`62c144d`](https://github.com/friskipradana/y-panel/commit/62c144d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.71...v1.88.72

## [1.88.71] - 2026-11-24

2 perubahan, utamanya redesign Adminer with native Reneo workstation theme (light/dark) and strip legacy default.css.

### Fitur baru
- **adminer:** Redesign Adminer with native Reneo workstation theme (light/dark) and strip legacy default.css ([`45a9d3e`](https://github.com/friskipradana/y-panel/commit/45a9d3e))

### Pemeliharaan
- **httpserver:** Remove unused adminerRestPath and convert catalog ID if-else chains to switch ([`3862b40`](https://github.com/friskipradana/y-panel/commit/3862b40))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.70...v1.88.71

## [1.88.70] - 2026-11-24

Support .zip, chunked uploads up to 5GB, and async background SQL import without timeout.

### Fitur baru
- **database:** Support .zip, chunked uploads up to 5GB, and async background SQL import without timeout ([`20b5fc5`](https://github.com/friskipradana/y-panel/commit/20b5fc5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.69...v1.88.70

## [1.88.69] - 2026-11-24

Serve modern Reneo theme as same-origin stylesheet to satisfy Adminer CSP.

### Perbaikan
- **adminer:** Serve modern Reneo theme as same-origin stylesheet to satisfy Adminer CSP ([`3be7e35`](https://github.com/friskipradana/y-panel/commit/3be7e35))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.68...v1.88.69

## [1.88.68] - 2026-11-24

Add lightweight WhoDB client, modern Reneo Adminer theme, and direct SQL import/export.

### Fitur baru
- **database:** Add lightweight WhoDB client, modern Reneo Adminer theme, and direct SQL import/export ([`9c2974d`](https://github.com/friskipradana/y-panel/commit/9c2974d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.67...v1.88.68

## [1.88.67] - 2026-11-24

Skip docker inspect on static DBX assets and exempt /dbx/assets from page rate limit.

### Perbaikan
- **dbx:** Skip docker inspect on static DBX assets and exempt /dbx/assets from page rate limit ([`e263012`](https://github.com/friskipradana/y-panel/commit/e263012))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.66...v1.88.67

## [1.88.66] - 2026-11-23

Scope DBX connection list strictly to the opened database.

### Perbaikan
- **dbx:** Scope DBX connection list strictly to the opened database ([`04e157c`](https://github.com/friskipradana/y-panel/commit/04e157c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.65...v1.88.66

## [1.88.65] - 2026-11-23

Escape ampersand in Docker panel SVG aria-label.

### Perbaikan
- **icons:** Escape ampersand in Docker panel SVG aria-label ([`6ea1e2a`](https://github.com/friskipradana/y-panel/commit/6ea1e2a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.64...v1.88.65

## [1.88.64] - 2026-11-23

Auto-provision managed PostgreSQL database for Reneo Resto on install.

### Fitur baru
- **catalog:** Auto-provision managed PostgreSQL database for Reneo Resto on install ([`e30cbec`](https://github.com/friskipradana/y-panel/commit/e30cbec))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.63...v1.88.64

## [1.88.63] - 2026-11-23

Use authentic Reneo R monogram logos for Reneo Icons and Reneo Resto.

### Perbaikan
- **icons:** Use authentic Reneo R monogram logos for Reneo Icons and Reneo Resto ([`4b02749`](https://github.com/friskipradana/y-panel/commit/4b02749))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.62...v1.88.63

## [1.88.62] - 2026-11-23

Add official Reneo Resto multi-tenant SaaS to app catalog.

### Fitur baru
- **catalog:** Add official Reneo Resto multi-tenant SaaS to app catalog ([`5f4068a`](https://github.com/friskipradana/y-panel/commit/5f4068a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.61...v1.88.62

## [1.88.61] - 2026-11-23

Replace all built-in panel icons with bespoke Reneo SVG set.

### Fitur baru
- **icons:** Replace all built-in panel icons with bespoke Reneo SVG set ([`0692053`](https://github.com/friskipradana/y-panel/commit/0692053))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.60...v1.88.61

## [1.88.60] - 2026-11-23

Add official Reneo Icons service to app catalog.

### Fitur baru
- **catalog:** Add official Reneo Icons service to app catalog ([`4784940`](https://github.com/friskipradana/y-panel/commit/4784940))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.59...v1.88.60

## [1.88.59] - 2026-11-23

Hide dock scrollbar and move icon/dock styles to Desktop & Taskbar settings.

### Perbaikan
- **desktop,dock:** Hide dock scrollbar and move icon/dock styles to Desktop & Taskbar settings ([`70a0948`](https://github.com/friskipradana/y-panel/commit/70a0948))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.58...v1.88.59

## [1.88.58] - 2026-11-23

Add desktop icon and dock style presets in settings.

### Fitur baru
- **appearance:** Add desktop icon and dock style presets in settings ([`d605709`](https://github.com/friskipradana/y-panel/commit/d605709))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.57...v1.88.58

## [1.88.57] - 2026-11-23

Show Official Reneo badge for reneo-skills in installed apps view.

### Perbaikan
- **app-catalog:** Show Official Reneo badge for reneo-skills in installed apps view ([`33a08be`](https://github.com/friskipradana/y-panel/commit/33a08be))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.56...v1.88.57

## [1.88.56] - 2026-11-23

Self-heal firewall restore errors and attach reneo-internal on access restore.

### Perbaikan
- **databases:** Self-heal firewall restore errors and attach reneo-internal on access restore ([`187e639`](https://github.com/friskipradana/y-panel/commit/187e639))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.55...v1.88.56

## [1.88.55] - 2026-11-23

Auto-start ready managed DBs and repair reneo-internal network for all apps on startup.

### Perbaikan
- **databases:** Auto-start ready managed DBs and repair reneo-internal network for all apps on startup ([`f27244b`](https://github.com/friskipradana/y-panel/commit/f27244b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.54...v1.88.55

## [1.88.54] - 2026-11-23

Map reneo-skills brand icon in BRAND_ICON_MAP.

### Perbaikan
- **app-icon:** Map reneo-skills brand icon in BRAND_ICON_MAP ([`2ecb49b`](https://github.com/friskipradana/y-panel/commit/2ecb49b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.53...v1.88.54

## [1.88.53] - 2026-11-23

2 perubahan, utamanya add Reneo Skills app and icon (v1.88.53).

### Fitur baru
- **catalog:** Add Reneo Skills app and icon (v1.88.53) ([`41fa0b6`](https://github.com/friskipradana/y-panel/commit/41fa0b6))

### Pemeliharaan
- Align version before release:patch ([`e1ec847`](https://github.com/friskipradana/y-panel/commit/e1ec847))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.52...v1.88.53

## [1.88.52] - 2026-11-22

Fix nil-pointer panic in `orderBaseURL` when background app license expiry reminders run without an HTTP request.

### Perbaikan
- **httpserver:** Guard `nil *http.Request` in `orderBaseURL` and `publicBaseURL` to prevent startup crash loop in `runPlanExpiryLoop`

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.51...v1.88.52

## [1.88.51] - 2026-11-22

Support monthly+annual bundled creation with annual discount and auto-sync paired plan features.

### Fitur baru
- **app-licenses:** Support monthly+annual bundled creation with annual discount and auto-sync paired plan features ([`57d6d6c`](https://github.com/friskipradana/y-panel/commit/57d6d6c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.50...v1.88.51

## [1.88.50] - 2026-11-22

Keep annual plan quotas and features identical to monthly plans (billing discount only).

### Perbaikan
- **license:** Keep annual plan quotas and features identical to monthly plans (billing discount only) ([`df787ba`](https://github.com/friskipradana/y-panel/commit/df787ba))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.49...v1.88.50

## [1.88.49] - 2026-11-22

Set starter baseline to 1000 contacts, 250MB, 2000 broadcasts, no live chat/CSAT.

### Perbaikan
- **license:** Set starter baseline to 1000 contacts, 250MB, 2000 broadcasts, no live chat/CSAT ([`1100c03`](https://github.com/friskipradana/y-panel/commit/1100c03))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.48...v1.88.49

## [1.88.48] - 2026-11-22

Add original price, discount badge, promo validity, and identity switch limit controls in plan modals and UI.

### Fitur baru
- **app-licenses:** Add original price, discount badge, promo validity, and identity switch limit controls in plan modals and UI ([`25e011f`](https://github.com/friskipradana/y-panel/commit/25e011f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.47...v1.88.48

## [1.88.47] - 2026-11-22

3 perubahan, utamanya add original_price_amount, discount_percent, and promo_valid_until to app_license_plans.

### Fitur baru
- **database:** Add original_price_amount, discount_percent, and promo_valid_until to app_license_plans ([`ebbdac1`](https://github.com/friskipradana/y-panel/commit/ebbdac1))

### Perbaikan
- **license:** Update default plans to proportional ~2x benefit ladder and enforce features update ([`d66dce3`](https://github.com/friskipradana/y-panel/commit/d66dce3))
- **license:** Calibrate charm-pricing ladder (49k/99k/199k/399k) and ensure plan sync in DB ([`e72ec73`](https://github.com/friskipradana/y-panel/commit/e72ec73))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.46...v1.88.47

## [1.88.46] - 2026-11-22

2 perubahan, utamanya align tiered benefit scaling and realistic quota progressions from starter baseline.

### Perbaikan
- **license:** Align tiered benefit scaling and realistic quota progressions from starter baseline ([`139d2f6`](https://github.com/friskipradana/y-panel/commit/139d2f6))
- **license:** Sync crm app license plans and profitable enterprise pricing ([`4c251dd`](https://github.com/friskipradana/y-panel/commit/4c251dd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.45...v1.88.46

## [1.88.45] - 2026-11-21

Optimize mobile view with collapsible feature details and expandable order summary.

### Fitur baru
- **order:** Optimize mobile view with collapsible feature details and expandable order summary ([`70588cc`](https://github.com/friskipradana/y-panel/commit/70588cc))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.44...v1.88.45

## [1.88.44] - 2026-11-21

Align default subscription plans and correct enterprise annual pricing.

### Perbaikan
- **license:** Align default subscription plans and correct enterprise annual pricing ([`99e4269`](https://github.com/friskipradana/y-panel/commit/99e4269))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.43...v1.88.44

## [1.88.43] - 2026-11-21

Rapikan layout halaman order hosting untuk desktop 2-kolom dan mobile.

### Fitur baru
- **order:** Rapikan layout halaman order hosting untuk desktop 2-kolom dan mobile ([`0c6e9e5`](https://github.com/friskipradana/y-panel/commit/0c6e9e5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.42...v1.88.43

## [1.88.42] - 2026-11-21

Pembaruan rutin stabilitas dan pemeliharaan sistem Reneo.

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.40...v1.88.42

## [1.88.36] - 2026-11-20

Bump Reneo SIDesa default version to 1.0.6.

### Fitur baru
- **appcatalog:** Bump Reneo SIDesa default version to 1.0.6 ([`901a55d`](https://github.com/friskipradana/y-panel/commit/901a55d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.35...v1.88.36

## [1.88.35] - 2026-11-20

Bump Reneo SIDesa to v1.0.5 with /desa/sugihwaras path routing.

### Fitur baru
- **appcatalog:** Bump Reneo SIDesa to v1.0.5 with /desa/sugihwaras path routing ([`52149c4`](https://github.com/friskipradana/y-panel/commit/52149c4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.34...v1.88.35

## [1.88.34] - 2026-11-20

Bump Reneo SIDesa default version to 1.0.4.

### Fitur baru
- **appcatalog:** Bump Reneo SIDesa default version to 1.0.4 ([`ba8b994`](https://github.com/friskipradana/y-panel/commit/ba8b994))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.33...v1.88.34

## [1.88.33] - 2026-11-20

Show Official Reneo badge on installed Reneo SIDesa and bump version to 1.0.3.

### Perbaikan
- **appcatalog:** Show Official Reneo badge on installed Reneo SIDesa and bump version to 1.0.3 ([`789c774`](https://github.com/friskipradana/y-panel/commit/789c774))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.32...v1.88.33

## [1.88.32] - 2026-11-20

Bump Reneo SIDesa default catalog version to 1.0.2 with SaaS landing flow.

### Fitur baru
- **appcatalog:** Bump Reneo SIDesa default catalog version to 1.0.2 with SaaS landing flow ([`54fc1cd`](https://github.com/friskipradana/y-panel/commit/54fc1cd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.31...v1.88.32

## [1.88.31] - 2026-11-20

3 perubahan, utamanya use public ghcr.io/aknalre/reneo-sidesa image and auto-provision PostgreSQL & internal network.

### Perbaikan
- **appcatalog:** Use public ghcr.io/aknalre/reneo-sidesa image and auto-provision PostgreSQL & internal network ([`401fc52`](https://github.com/friskipradana/y-panel/commit/401fc52))

### Dokumentasi
- **brand:** Tambah diagram visual pembentukan logo CRM dan SIDesa ([`86a58d1`](https://github.com/friskipradana/y-panel/commit/86a58d1))
- **brand:** Tambah dokumentasi filosofi logo produk Reneo (CRM & SIDesa) ([`f60c98c`](https://github.com/friskipradana/y-panel/commit/f60c98c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.30...v1.88.31

## [1.88.30] - 2026-11-20

Update Reneo SIDesa app icon with Reneo R monogram.

### Fitur baru
- **brand:** Update Reneo SIDesa app icon with Reneo R monogram ([`5ca3bc2`](https://github.com/friskipradana/y-panel/commit/5ca3bc2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.29...v1.88.30

## [1.88.29] - 2026-11-20

Add Reneo SIDesa app icon in catalog and desktop.

### Fitur baru
- **icons:** Add Reneo SIDesa app icon in catalog and desktop ([`becdd76`](https://github.com/friskipradana/y-panel/commit/becdd76))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.28...v1.88.29

## [1.88.28] - 2026-11-20

Register Reneo SIDesa official service (reneo-sidesa).

### Fitur baru
- **app-catalog:** Register Reneo SIDesa official service (reneo-sidesa) ([`6ab7d53`](https://github.com/friskipradana/y-panel/commit/6ab7d53))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.27...v1.88.28

## [1.88.27] - 2026-11-20

Use in-memory HTTP transport in TestCachedCloudflareZonesAndRevisionCache.

### Perbaikan
- **test:** Use in-memory HTTP transport in TestCachedCloudflareZonesAndRevisionCache ([`d8f818e`](https://github.com/friskipradana/y-panel/commit/d8f818e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.26...v1.88.27

## [1.88.26] - 2026-11-20

Adjust default document and media storage quotas on reneo-crm license plans to realistic tiers.

### Perbaikan
- **app-licenses:** Adjust default storage quotas (250 MB / 1 GB / 3 GB / 10 GB) and per-file attachment limits (5 / 10 / 20 / 35 MB) across Starter, Growth Pro, Business AI, and Enterprise tiers

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.25...v1.88.26

## [1.88.25] - 2026-11-20

Auto-bypass app license checks for active hosting superadmin accounts.

### Fitur baru
- **app-catalog:** Auto-bypass app license for hosting superadmin accounts ([`b567fca`](https://github.com/friskipradana/y-panel/commit/b567fca))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.24...v1.88.25

## [1.88.24] - 2026-11-20

Add storage and attachment size quotas to reneo-crm license plans.

### Fitur baru
- **app-licenses:** Add storage and attachment size quotas to reneo-crm license plans ([`21d1021`](https://github.com/friskipradana/y-panel/commit/21d1021))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.23...v1.88.24

## [1.88.23] - 2026-11-20

2 perubahan, utamanya include renewal checkout/invoice links and signup credentials in buyer WhatsApp notices.

### Fitur baru
- **notify:** Include renewal checkout/invoice links and signup credentials in buyer WhatsApp notices ([`10f1633`](https://github.com/friskipradana/y-panel/commit/10f1633))

### Pemeliharaan
- **notify:** Fix SA4000 test comparison and remove unused sessionOf method ([`a135c96`](https://github.com/friskipradana/y-panel/commit/a135c96))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.22...v1.88.23

## [1.88.22] - 2026-11-20

3 perubahan, utamanya hide reneo-crm for non-superadmin and add shared CRM desktop window.

### Fitur baru
- **app-catalog:** Hide reneo-crm for non-superadmin and add shared CRM desktop window ([`db68eca`](https://github.com/friskipradana/y-panel/commit/db68eca))

### Dokumentasi
- **rules:** Sync and tighten anti-slop skill across agents, claude, and GEMINI rules ([`16a8b90`](https://github.com/friskipradana/y-panel/commit/16a8b90))
- **skills:** Install design-ui-audit skill ([`c1a47fd`](https://github.com/friskipradana/y-panel/commit/c1a47fd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.21...v1.88.22

## [1.88.21] - 2026-11-19

Add public inquiry endpoint notifying panel admins and buyer via WhatsApp.

### Fitur baru
- **app-catalog:** Add public inquiry endpoint notifying panel admins and buyer via WhatsApp ([`f518f86`](https://github.com/friskipradana/y-panel/commit/f518f86))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.20...v1.88.21

## [1.88.20] - 2026-11-19

Detect Docker & App Catalog tunnel targets and accept buyerPhone on CRM trial.

### Fitur baru
- **tunnels,app-licenses:** Detect Docker & App Catalog tunnel targets and accept buyerPhone on CRM trial ([`d1a9d6c`](https://github.com/friskipradana/y-panel/commit/d1a9d6c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.19...v1.88.20

## [1.88.19] - 2026-11-19

Serve cached remote tags non-blocking with background warmup and negative cache.

### Performa
- **app-catalog:** Serve cached remote tags non-blocking with background warmup and negative cache ([`ba91f6b`](https://github.com/friskipradana/y-panel/commit/ba91f6b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.18...v1.88.19

## [1.88.18] - 2026-11-19

Protect fakeCloudflare recorded slice with mutex for concurrent probes.

### Pemeliharaan
- **cloudflare:** Protect fakeCloudflare recorded slice with mutex for concurrent probes ([`3903e6d`](https://github.com/friskipradana/y-panel/commit/3903e6d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.17...v1.88.18

## [1.88.17] - 2026-11-19

Resolve unusedparams, unusedfunc, and staticcheck S1017 diagnostics.

### Pemeliharaan
- **lint:** Resolve unusedparams, unusedfunc, and staticcheck S1017 diagnostics ([`a0aadb7`](https://github.com/friskipradana/y-panel/commit/a0aadb7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.16...v1.88.17

## [1.88.16] - 2026-11-19

Optimize DB hot-paths, Cloudflare pooling/caching, and polling; fix(cloudflare): responsive WAF & security UI.

### Performa
- **runtime:** Optimize DB hot-paths, Cloudflare pooling/caching, and polling; fix(cloudflare): responsive WAF & security UI ([`d070e0c`](https://github.com/friskipradana/y-panel/commit/d070e0c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.15...v1.88.16

## [1.88.15] - 2026-11-19

Add Bot Management, AI crawler skip preset, and custom WAF controls.

### Fitur baru
- **cloudflare:** Add Bot Management, AI crawler skip preset, and custom WAF controls ([`7d3309e`](https://github.com/friskipradana/y-panel/commit/7d3309e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.14...v1.88.15

## [1.88.14] - 2026-11-19

Include installed Reneo CRM landing and llms links in root sitemap and llms.txt.

### Fitur baru
- **seo:** Include installed Reneo CRM landing and llms links in root sitemap and llms.txt ([`e26a8c4`](https://github.com/friskipradana/y-panel/commit/e26a8c4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.13...v1.88.14

## [1.88.13] - 2026-11-19

Enforce allowed hostname/domain guard and verified Reneo env on reneo-crm deploy.

### Fitur baru
- **catalog:** Enforce allowed hostname/domain guard and verified Reneo env on reneo-crm deploy ([`8dce74d`](https://github.com/friskipradana/y-panel/commit/8dce74d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.12...v1.88.13

## [1.88.12] - 2026-11-19

Render update release notes with markdown formatter.

### Perbaikan
- **settings:** Render update release notes with markdown formatter ([`903830a`](https://github.com/friskipradana/y-panel/commit/903830a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.11...v1.88.12

## [1.88.11] - 2026-11-19

Allow public SEO, llms.txt, and landing paths through CRM app gateway.

### Perbaikan
- **catalog:** Allow public SEO, llms.txt, and landing paths through CRM app gateway ([`11645a6`](https://github.com/friskipradana/y-panel/commit/11645a6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.10...v1.88.11

## [1.88.10] - 2026-11-19

Resolve running version on floating tags, eliminate false updates, and prefer semver releases.

### Perbaikan
- **catalog:** Resolve running version on floating tags, eliminate false updates, and prefer semver releases ([`5fd65e5`](https://github.com/friskipradana/y-panel/commit/5fd65e5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.9...v1.88.10

## [1.88.9] - 2026-11-18

Detect remote OCI image versions, show upgrade version info, and register CRM v1.6.27.

### Fitur baru
- **catalog:** Detect remote OCI image versions, show upgrade version info, and register CRM v1.6.27 ([`9ed9aee`](https://github.com/friskipradana/y-panel/commit/9ed9aee))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.8...v1.88.9

## [1.88.8] - 2026-11-18

Register CRM Services v1.6.26 in app catalog.

### Fitur baru
- **catalog:** Register CRM Services v1.6.26 in app catalog ([`7e36224`](https://github.com/friskipradana/y-panel/commit/7e36224))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.7...v1.88.8

## [1.88.7] - 2026-11-18

Register CRM Services v1.6.25 in app catalog.

### Fitur baru
- **catalog:** Register CRM Services v1.6.25 in app catalog ([`c0f32fe`](https://github.com/friskipradana/y-panel/commit/c0f32fe))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.6...v1.88.7

## [1.88.6] - 2026-11-18

Add crm-services v1.6.24 with desktop UX polish and media library labels.

### Fitur baru
- **catalog:** Add crm-services v1.6.24 with desktop UX polish and media library labels ([`f06c704`](https://github.com/friskipradana/y-panel/commit/f06c704))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.5...v1.88.6

## [1.88.5] - 2026-11-18

Add crm-services v1.6.23 with enhanced label filters and visual badges.

### Fitur baru
- **catalog:** Add crm-services v1.6.23 with enhanced label filters and visual badges ([`5ef3ba9`](https://github.com/friskipradana/y-panel/commit/5ef3ba9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.4...v1.88.5

## [1.88.4] - 2026-11-18

Register crm-services v1.6.22 with WAHA unpin and pin fix.

### Fitur baru
- **catalog:** Register crm-services v1.6.22 with WAHA unpin and pin fix ([`05dd046`](https://github.com/friskipradana/y-panel/commit/05dd046))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.3...v1.88.4

## [1.88.3] - 2026-11-18

Register crm-services v1.6.21 in app catalog.

### Fitur baru
- **catalog:** Register crm-services v1.6.21 in app catalog ([`0ded9a7`](https://github.com/friskipradana/y-panel/commit/0ded9a7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.2...v1.88.3

## [1.88.2] - 2026-11-18

Register crm-services v1.6.20 in app catalog.

### Fitur baru
- **catalog:** Register crm-services v1.6.20 in app catalog ([`6f9dffa`](https://github.com/friskipradana/y-panel/commit/6f9dffa))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.1...v1.88.2

## [1.88.1] - 2026-11-18

Register crm-services v1.6.19 in app catalog.

### Fitur baru
- **catalog:** Register crm-services v1.6.19 in app catalog ([`01cb505`](https://github.com/friskipradana/y-panel/commit/01cb505))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.88.0...v1.88.1

## [1.88.0] - 2026-11-17

16 perubahan, utamanya register crm-services v1.6.18 in app catalog.

### Fitur baru
- **app-catalog:** Add reneo-crm v1.6.5 to catalog spec ([`f070a84`](https://github.com/friskipradana/y-panel/commit/f070a84))
- **app-catalog:** Add reneo-crm v1.6.4 to catalog spec ([`ea3bce2`](https://github.com/friskipradana/y-panel/commit/ea3bce2))
- **catalog:** Register crm-services v1.6.18 in app catalog ([`970f45d`](https://github.com/friskipradana/y-panel/commit/970f45d))
- **catalog:** Register crm-services v1.6.17 in app catalog ([`82f3d9f`](https://github.com/friskipradana/y-panel/commit/82f3d9f))
- **catalog:** Register reneo-crm v1.6.16 with audit message retention ([`57115b0`](https://github.com/friskipradana/y-panel/commit/57115b0))
- **catalog:** Register reneo-crm v1.6.11 in catalog versions ([`8991b3d`](https://github.com/friskipradana/y-panel/commit/8991b3d))
- **catalog:** Register reneo-crm v1.6.10 in catalog versions ([`ba103d5`](https://github.com/friskipradana/y-panel/commit/ba103d5))
- **catalog:** Register reneo-crm v1.6.8 in catalog versions ([`47ba8e1`](https://github.com/friskipradana/y-panel/commit/47ba8e1))
- **catalog:** Register reneo-crm v1.6.7 in catalog versions ([`a21d664`](https://github.com/friskipradana/y-panel/commit/a21d664))

### Perbaikan
- **app-catalog:** Stop ensureManagedDependencyDB from reusing unrelated app Postgres DBs and register reneo-crm v1.6.9 ([`257d000`](https://github.com/friskipradana/y-panel/commit/257d000))
- **app-catalog:** Ensure reneo-internal compose networks & dependencies for reneo-crm v1.6.6 ([`e5fd186`](https://github.com/friskipradana/y-panel/commit/e5fd186))
- **docker:** Accurately detect in-use images by ImageID and prevent deletion conflicts ([`a9d5101`](https://github.com/friskipradana/y-panel/commit/a9d5101))

### Pemeliharaan
- **catalog:** Add crm-services 1.6.15 ([`ecc7eec`](https://github.com/friskipradana/y-panel/commit/ecc7eec))
- **catalog:** Add crm-services 1.6.14 ([`8ab98b0`](https://github.com/friskipradana/y-panel/commit/8ab98b0))
- **catalog:** Add crm-services 1.6.13 ([`52ce5b7`](https://github.com/friskipradana/y-panel/commit/52ce5b7))
- **catalog:** Add crm-services 1.6.12 ([`66e7512`](https://github.com/friskipradana/y-panel/commit/66e7512))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.87.2...v1.88.0

## [1.87.2] - 2026-11-17

Add reneo-crm v1.6.3, v1.6.2, v1.6.1, v1.6.0, v1.5.6 versions to catalog spec.

### Fitur baru
- **app-catalog:** Add reneo-crm v1.6.3, v1.6.2, v1.6.1, v1.6.0, v1.5.6 versions to catalog spec ([`cd0b946`](https://github.com/friskipradana/y-panel/commit/cd0b946))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.87.1...v1.87.2

## [1.87.1] - 2026-11-17

Expand license feature set and update pricing tiers.

### Fitur baru
- **order:** Expand license feature set and update pricing tiers ([`2f32927`](https://github.com/friskipradana/y-panel/commit/2f32927))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.87.0...v1.87.1

## [1.87.0] - 2026-11-17

Show hosting plan benefits and add license add-on stepper.

### Fitur baru
- **order:** Show hosting plan benefits and add license add-on stepper ([`1a2881c`](https://github.com/friskipradana/y-panel/commit/1a2881c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.86.0...v1.87.0

## [1.86.0] - 2026-11-16

Improve boot resilience and app stability.

### Fitur baru
- **ui:** Improve boot resilience and app stability ([`e135cef`](https://github.com/friskipradana/y-panel/commit/e135cef))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.14...v1.86.0

## [1.85.14] - 2026-11-16

4 perubahan, utamanya unify control sizing, search field layout, segmented tabs, and reduce redundant icons.

### Perbaikan
- **docker:** Improve mobile topbar wrapping, log toolbar parity, and image/network/template delete spinners ([`13bc093`](https://github.com/friskipradana/y-panel/commit/13bc093))
- **metrics:** Stabilize 1s bandwidth sampling, filter virtual NICs, and sync live history ([`6064bc7`](https://github.com/friskipradana/y-panel/commit/6064bc7))
- **speedtest:** Abort browser streams cleanly and add stop endpoint for server tests ([`78cfbe9`](https://github.com/friskipradana/y-panel/commit/78cfbe9))
- **ui:** Unify control sizing, search field layout, segmented tabs, and reduce redundant icons ([`d146cdd`](https://github.com/friskipradana/y-panel/commit/d146cdd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.13...v1.85.14

## [1.85.13] - 2026-11-16

Fix YAML mapping env insertion, self-heal mixed compose env, and validate before delete.

### Perbaikan
- **appcatalog:** Fix YAML mapping env insertion, self-heal mixed compose env, and validate before delete ([`fb1b239`](https://github.com/friskipradana/y-panel/commit/fb1b239))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.12...v1.85.13

## [1.85.12] - 2026-11-16

2 perubahan, utamanya repair CSS theme tokens, real invoice payment methods, order addon visibility, and landing accessibility.

### Perbaikan
- **appcatalog:** Harden proxy isolation, atomic license tx, trialDays, and invoice addon accounting ([`82dbc8f`](https://github.com/friskipradana/y-panel/commit/82dbc8f))
- **ui:** Repair CSS theme tokens, real invoice payment methods, order addon visibility, and landing accessibility ([`c9c9783`](https://github.com/friskipradana/y-panel/commit/c9c9783))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.11...v1.85.12

## [1.85.11] - 2026-11-15

Enforce app token auth, superadmin RBAC, and payment matching on CRM licenses.

### Perbaikan
- **appcatalog:** Enforce app token auth, superadmin RBAC, and payment matching on CRM licenses ([`3e5487d`](https://github.com/friskipradana/y-panel/commit/3e5487d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.10...v1.85.11

## [1.85.10] - 2026-11-15

Enforce strict domain isolation on /app/{slug} gateway.

### Perbaikan
- **appcatalog:** Enforce strict domain isolation on /app/{slug} gateway ([`ea2857d`](https://github.com/friskipradana/y-panel/commit/ea2857d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.9...v1.85.10

## [1.85.9] - 2026-11-15

Scope public /app gateway by panel host owner and prioritize superadmin.

### Perbaikan
- **appcatalog:** Scope public /app gateway by panel host owner and prioritize superadmin ([`7a61372`](https://github.com/friskipradana/y-panel/commit/7a61372))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.8...v1.85.9

## [1.85.8] - 2026-11-15

Preserve image name and version fallback for untagged/dangling images.

### Perbaikan
- **docker:** Preserve image name and version fallback for untagged/dangling images ([`307dd8f`](https://github.com/friskipradana/y-panel/commit/307dd8f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.7...v1.85.8

## [1.85.7] - 2026-11-15

Force pull image on catalog install and fallback redeploy.

### Perbaikan
- **appcatalog:** Force pull image on catalog install and fallback redeploy ([`1761719`](https://github.com/friskipradana/y-panel/commit/1761719))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.6...v1.85.7

## [1.85.6] - 2026-11-15

Force compose pull and fail fast on stale container removal during upgrade.

### Perbaikan
- **appcatalog:** Force compose pull and fail fast on stale container removal during upgrade ([`73b40ec`](https://github.com/friskipradana/y-panel/commit/73b40ec))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.5...v1.85.6

## [1.85.5] - 2026-11-15

2 perubahan, utamanya default Background roadmap to step 03 (chance) open on load.

### Fitur baru
- **landing:** Default Background roadmap to step 03 (chance) open on load ([`fc2cdfd`](https://github.com/friskipradana/y-panel/commit/fc2cdfd))

### Perbaikan
- **landing:** Deactivate previous step color when opening another Background milestone ([`ba407a6`](https://github.com/friskipradana/y-panel/commit/ba407a6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.4...v1.85.5

## [1.85.4] - 2026-11-15

Make Background roadmap click-to-reveal.

### Fitur baru
- **landing:** Make Background roadmap click-to-reveal ([`6d34c6f`](https://github.com/friskipradana/y-panel/commit/6d34c6f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.3...v1.85.4

## [1.85.3] - 2026-11-15

Clarify proxy/direct toggle and show Proxy Mode hint in direct mode.

### Perbaikan
- **apps:** Clarify proxy/direct toggle and show Proxy Mode hint in direct mode ([`211e12d`](https://github.com/friskipradana/y-panel/commit/211e12d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.2...v1.85.3

## [1.85.2] - 2026-11-15

Refine Background roadmap card tokens and alignment.

### Peningkatan
- **landing:** Refine Background roadmap card tokens and alignment ([`aa13d5d`](https://github.com/friskipradana/y-panel/commit/aa13d5d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.1...v1.85.2

## [1.85.1] - 2026-11-15

Add -- +goose Up/Down annotations to migrations 000048 and 000049.

### Perbaikan
- **db:** Add -- +goose Up/Down annotations to migrations 000048 and 000049 ([`512bc19`](https://github.com/friskipradana/y-panel/commit/512bc19))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.85.0...v1.85.1

## [1.85.0] - 2026-11-15

3 perubahan, utamanya allow selectable +Reneo CRM app & license add-on at checkout.

### Fitur baru
- **hosting:** Allow selectable +Reneo CRM app & license add-on at checkout ([`11eace5`](https://github.com/friskipradana/y-panel/commit/11eace5))
- **hosting:** Support bundling app catalog license in hosting plans ([`3d35574`](https://github.com/friskipradana/y-panel/commit/3d35574))

### Perbaikan
- **db:** Widen installed_apps.icon_key to TEXT for image URLs ([`2bc07e8`](https://github.com/friskipradana/y-panel/commit/2bc07e8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.84.2...v1.85.0

## [1.84.2] - 2026-11-15

4 perubahan, utamanya persist last visited route per app window in localStorage.

### Fitur baru
- **app-catalog:** Persist last visited route per app window in localStorage ([`263c92a`](https://github.com/friskipradana/y-panel/commit/263c92a))

### Perbaikan
- **app-catalog:** Normalize leading slash in isPublicReneoCrmPath so public assets/APIs load without 401 ([`377f47f`](https://github.com/friskipradana/y-panel/commit/377f47f))

### Peningkatan
- **landing:** Render background section as a responsive 4-step roadmap ([`7080664`](https://github.com/friskipradana/y-panel/commit/7080664))

### Pemeliharaan
- **webserver:** Match listen 443 and :443 instead of bare 443 to avoid t.TempDir collision ([`a40ef42`](https://github.com/friskipradana/y-panel/commit/a40ef42))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.84.1...v1.84.2

## [1.84.1] - 2026-11-15

Make comparison mobile-responsive and replace background journey with clean numbered grid.

### Peningkatan
- **landing:** Make comparison mobile-responsive and replace background journey with clean numbered grid ([`f4dbc34`](https://github.com/friskipradana/y-panel/commit/f4dbc34))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.84.0...v1.84.1

## [1.84.0] - 2026-11-15

Add comparison section and update module descriptions.

### Fitur baru
- **landing:** Add comparison section and update module descriptions ([`361e7fb`](https://github.com/friskipradana/y-panel/commit/361e7fb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.45...v1.84.0

## [1.83.45] - 2026-11-15

Restore white front bubble on reneo-crm icon and bump cache.

### Peningkatan
- **icons:** Restore white front bubble on reneo-crm icon and bump cache ([`ec1cf17`](https://github.com/friskipradana/y-panel/commit/ec1cf17))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.44...v1.83.45

## [1.83.44] - 2026-11-15

Add prebuilt linux/arm (ARMv7/Armbian 32-bit) agent alongside arm64 and amd64.

### Pemeliharaan
- **installer:** Add prebuilt linux/arm (ARMv7/Armbian 32-bit) agent alongside arm64 and amd64 ([`bd97e73`](https://github.com/friskipradana/y-panel/commit/bd97e73))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.43...v1.83.44

## [1.83.43] - 2026-11-15

4 perubahan, utamanya bump sw.js CACHE_VERSION to reneo-pwa-v2 to clear stale cached icons.

### Perbaikan
- **app-catalog:** Allow /logo.svg in isPublicReneoCrmPath ([`3ae58e1`](https://github.com/friskipradana/y-panel/commit/3ae58e1))
- **icons:** Bust browser cache for updated reneo-crm.svg ([`a57d9f3`](https://github.com/friskipradana/y-panel/commit/a57d9f3))
- **pwa:** Bump sw.js CACHE_VERSION to reneo-pwa-v2 to clear stale cached icons ([`456bc81`](https://github.com/friskipradana/y-panel/commit/456bc81))

### Peningkatan
- **icons:** Refine reneo-crm front bubble to soft emerald (#6EE7B7) ([`a9cf13c`](https://github.com/friskipradana/y-panel/commit/a9cf13c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.42...v1.83.43

## [1.83.42] - 2026-11-15

3 perubahan, utamanya unify reneo-crm icon into dual-bubble omnichannel mark with centered R.

### Perbaikan
- **app-catalog:** Update reneo-crm catalog, icon, and public /app/<slug>/ routing ([`e7246c8`](https://github.com/friskipradana/y-panel/commit/e7246c8))
- **icons:** Unify reneo-crm icon into dual-bubble omnichannel mark with centered R ([`ac134e5`](https://github.com/friskipradana/y-panel/commit/ac134e5))
- **icons:** Rebalance reneo-crm icon proportions (smaller R, prominent omnichannel bubble) ([`3fbe34f`](https://github.com/friskipradana/y-panel/commit/3fbe34f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.41...v1.83.42

## [1.83.41] - 2026-11-14

Remove duplicate icon in AppLicensesWindow header toolbar.

### Perbaikan
- **app-licenses:** Remove duplicate header icon in `AppLicensesWindow`

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.40...v1.83.41

## [1.83.40] - 2026-11-14

Enforce 1 active license session per app and align AppLicenses UI to Reneo design system.

### Fitur baru
- **app-licenses:** Enforce 1 active license session per app (`ACTIVE`/`TRIAL`) in database & API ([`106f03a`](https://github.com/friskipradana/y-panel/commit/106f03a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.39...v1.83.40

## [1.83.39] - 2026-11-14

Align AppLicenses UI to Reneo design system, replace shield icons, and add 7-day trial endpoint.

### Perbaikan
- **app-licenses:** Align AppLicenses UI to Reneo design system, replace shield icons with key icons, and add `POST /api/v1/app-catalog/trial` ([`158c80c`](https://github.com/friskipradana/y-panel/commit/158c80c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.38...v1.83.39

## [1.83.38] - 2026-11-14

Add update and rollback progress modal with extended pull timeout.

### Perbaikan
- **app-catalog:** Add update and rollback progress modal with extended pull timeout ([`07338e2`](https://github.com/friskipradana/y-panel/commit/07338e2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.37...v1.83.38

## [1.83.37] - 2026-11-14

Add multi-agent license limits, public CSAT proxy bypass, and tunnel publicUrls.

### Fitur baru
- **app-catalog:** Add multi-agent license limits, public CSAT proxy bypass, and tunnel publicUrls ([`63b498e`](https://github.com/friskipradana/y-panel/commit/63b498e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.36...v1.83.37

## [1.83.36] - 2026-11-14

Add version info, update check, rollback, and update release notes preview.

### Fitur baru
- **app-catalog,updater:** Add version info, update check, rollback, and update release notes preview ([`6ce7542`](https://github.com/friskipradana/y-panel/commit/6ce7542))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.35...v1.83.36

## [1.83.35] - 2026-11-14

Sync reneo-crm GHCR image, force-recreate on upgrade, and clean compose/data on uninstall.

### Perbaikan
- **app-catalog:** Sync reneo-crm GHCR image, force-recreate on upgrade, and clean compose/data on uninstall ([`67522cc`](https://github.com/friskipradana/y-panel/commit/67522cc))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.34...v1.83.35

## [1.83.34] - 2026-11-14

Pass WEBHOOK_URL for reneo-crm container.

### Perbaikan
- **app-catalog:** Pass WEBHOOK_URL for reneo-crm container ([`1a68d35`](https://github.com/friskipradana/y-panel/commit/1a68d35))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.33...v1.83.34

## [1.83.33] - 2026-11-14

Fix shutdown race, license invoice domain, and reneo-waha network.

### Perbaikan
- **server,notify,app-licenses:** Fix shutdown race, license invoice domain, and reneo-waha network ([`804cde8`](https://github.com/friskipradana/y-panel/commit/804cde8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.32...v1.83.33

## [1.83.32] - 2026-11-14

Isolate per-account wallpaper and add port conflict confirmation.

### Perbaikan
- **desktop,app-catalog:** Isolate per-account wallpaper and add port conflict confirmation ([`a549a83`](https://github.com/friskipradana/y-panel/commit/a549a83))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.31...v1.83.32

## [1.83.31] - 2026-11-14

Add Official Reneo badge for reneo-crm.

### Fitur baru
- **app-catalog:** Add Official Reneo badge for reneo-crm ([`3dab40c`](https://github.com/friskipradana/y-panel/commit/3dab40c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.30...v1.83.31

## [1.83.30] - 2026-11-14

2 perubahan, utamanya implement license suspension functionality.

### Fitur baru
- **app-licenses:** Implement license suspension functionality ([`d5d5d59`](https://github.com/friskipradana/y-panel/commit/d5d5d59))
- **app-licenses:** Restrict access and save buyer contact info ([`2395adb`](https://github.com/friskipradana/y-panel/commit/2395adb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.29...v1.83.30

## [1.83.29] - 2026-11-14

Add WhatsApp order notifications and align quota grid.

### Fitur baru
- **app-licenses:** Add WhatsApp order notifications and align quota grid ([`92aff42`](https://github.com/friskipradana/y-panel/commit/92aff42))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.28...v1.83.29

## [1.83.28] - 2026-11-14

Add notifications and events for app license orders.

### Fitur baru
- **api:** Add notifications and events for app license orders ([`5fa779b`](https://github.com/friskipradana/y-panel/commit/5fa779b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.27...v1.83.28

## [1.83.27] - 2026-11-14

Add edit license, edit plan, cancel invoice, and quota limits.

### Fitur baru
- **app-licenses:** Add edit license, edit plan, cancel invoice, and quota limits ([`4a356fa`](https://github.com/friskipradana/y-panel/commit/4a356fa))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.26...v1.83.27

## [1.83.26] - 2026-11-14

Implement app license plan updates.

### Fitur baru
- **api:** Implement app license plan updates ([`63ad064`](https://github.com/friskipradana/y-panel/commit/63ad064))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.25...v1.83.26

## [1.83.25] - 2026-11-14

Add license editing and order cancellation.

### Fitur baru
- **app-licenses:** Add license editing and order cancellation ([`d12d6a5`](https://github.com/friskipradana/y-panel/commit/d12d6a5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.24...v1.83.25

## [1.83.24] - 2026-11-14

Optimize license deletion and prevent response caching.

### Perbaikan
- **ui:** Optimize license deletion and prevent response caching ([`5d88356`](https://github.com/friskipradana/y-panel/commit/5d88356))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.23...v1.83.24

## [1.83.23] - 2026-11-14

Remove redundant default license checks in app_licenses.

### Peningkatan
- **db:** Remove redundant default license checks in app_licenses ([`c0bea01`](https://github.com/friskipradana/y-panel/commit/c0bea01))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.22...v1.83.23

## [1.83.22] - 2026-11-14

Add multiSession quota to crm plans and bump crm-services to 1.0.7.

### Fitur baru
- **licenses:** Add multiSession quota to crm plans and bump crm-services to 1.0.7 ([`8258dd0`](https://github.com/friskipradana/y-panel/commit/8258dd0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.21...v1.83.22

## [1.83.21] - 2026-11-13

Allow admins to delete any app license and bump crm-services to 1.0.6.

### Perbaikan
- **licenses:** Allow admins to delete any app license and bump crm-services to 1.0.6 ([`50b8df1`](https://github.com/friskipradana/y-panel/commit/50b8df1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.20...v1.83.21

## [1.83.20] - 2026-11-13

2 perubahan, utamanya replace native confirms with alertLib in license management.

### Fitur baru
- **ui:** Replace native confirms with alertLib in license management ([`f19d72d`](https://github.com/friskipradana/y-panel/commit/f19d72d))

### Perbaikan
- **app-catalog,licenses,middleware:** Return UNLICENSED fallback, allow host.docker.internal, modernize confirms, remove duplicate modal info ([`3c02630`](https://github.com/friskipradana/y-panel/commit/3c02630))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.19...v1.83.20

## [1.83.19] - 2026-11-13

2 perubahan, utamanya allow host.docker.internal in host guard.

### Perbaikan
- **httpserver:** Allow host.docker.internal in host guard ([`946a20c`](https://github.com/friskipradana/y-panel/commit/946a20c))

### Peningkatan
- **ui:** Simplify app installation subtitle ([`179fe39`](https://github.com/friskipradana/y-panel/commit/179fe39))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.18...v1.83.19

## [1.83.18] - 2026-11-13

Align license payment methods with hosting pattern and add crm v1.0.4.

### Perbaikan
- **app-catalog,licenses:** Align license payment methods with hosting pattern and add crm v1.0.4 ([`7e90d90`](https://github.com/friskipradana/y-panel/commit/7e90d90))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.17...v1.83.18

## [1.83.17] - 2026-11-13

Add network management for managed dependencies.

### Fitur baru
- **docker:** Add network management for managed dependencies ([`9be533e`](https://github.com/friskipradana/y-panel/commit/9be533e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.16...v1.83.17

## [1.83.16] - 2026-11-13

Improve docker image usage detection.

### Perbaikan
- **httpserver:** Improve docker image usage detection ([`a33a476`](https://github.com/friskipradana/y-panel/commit/a33a476))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.15...v1.83.16

## [1.83.15] - 2026-11-13

Improve slug uniqueness and error cleanup.

### Peningkatan
- **app-catalog:** Improve slug uniqueness and error cleanup ([`d89a1cb`](https://github.com/friskipradana/y-panel/commit/d89a1cb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.14...v1.83.15

## [1.83.14] - 2026-11-13

3 perubahan, utamanya implement automated managed database provisioning.

### Fitur baru
- **api:** Implement automated managed database provisioning ([`78c2d9d`](https://github.com/friskipradana/y-panel/commit/78c2d9d))
- **app-catalog:** Add support for custom catalog management ([`10b24b8`](https://github.com/friskipradana/y-panel/commit/10b24b8))

### Perbaikan
- **app-catalog:** Update app versions and fix shell locale issue ([`a8cacb8`](https://github.com/friskipradana/y-panel/commit/a8cacb8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.13...v1.83.14

## [1.83.13] - 2026-11-13

Label catalog containers in Docker and simplify uninstall modal.

### Fitur baru
- **app-catalog:** Label catalog containers in Docker and simplify uninstall modal ([`5406844`](https://github.com/friskipradana/y-panel/commit/5406844))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.12...v1.83.13

## [1.83.12] - 2026-11-13

Implement context propagation in Collector.

### Peningkatan
- **system:** Implement context propagation in Collector ([`8ca1b3c`](https://github.com/friskipradana/y-panel/commit/8ca1b3c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.11...v1.83.12

## [1.83.11] - 2026-11-13

Disable icon and color selection for existing apps.

### Peningkatan
- **ui:** Disable icon and color selection for existing apps ([`835c209`](https://github.com/friskipradana/y-panel/commit/835c209))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.10...v1.83.11

## [1.83.10] - 2026-11-13

2 perubahan, utamanya remove deprecated version for adguard-home.

### Perbaikan
- **app-catalog:** Remove deprecated version for adguard-home ([`5d441f4`](https://github.com/friskipradana/y-panel/commit/5d441f4))

### Peningkatan
- **ui:** Remove container auto-remove note from uninstall confirmation ([`f3d973f`](https://github.com/friskipradana/y-panel/commit/f3d973f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.9...v1.83.10

## [1.83.9] - 2026-11-13

Implement brand icons and expand application list.

### Fitur baru
- **app-catalog:** Implement brand icons and expand application list ([`da8e0d5`](https://github.com/friskipradana/y-panel/commit/da8e0d5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.8...v1.83.9

## [1.83.8] - 2026-11-13

Add reneo-crm to prefix exclusion list.

### Perbaikan
- **app-catalog:** Add reneo-crm to prefix exclusion list ([`56ea673`](https://github.com/friskipradana/y-panel/commit/56ea673))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.7...v1.83.8

## [1.83.7] - 2026-11-13

2 perubahan, utamanya add option to remove Docker image during uninstallation.

### Fitur baru
- **app-catalog:** Add option to remove Docker image during uninstallation ([`9f08547`](https://github.com/friskipradana/y-panel/commit/9f08547))

### Peningkatan
- **app-catalog:** Simplify uninstallation logic and UI ([`959633d`](https://github.com/friskipradana/y-panel/commit/959633d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.6...v1.83.7

## [1.83.6] - 2026-11-13

Update compose generation and app image registry.

### Peningkatan
- **docker:** Update compose generation and app image registry ([`d919340`](https://github.com/friskipradana/y-panel/commit/d919340))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.5...v1.83.6

## [1.83.5] - 2026-11-13

Automate WAHA configuration for reneo-crm.

### Fitur baru
- **app-catalog:** Automate WAHA configuration for reneo-crm ([`15fcf1a`](https://github.com/friskipradana/y-panel/commit/15fcf1a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.4...v1.83.5

## [1.83.4] - 2026-11-13

Add view mode toggle and optimize table layouts.

### Fitur baru
- **ui:** Add view mode toggle and optimize table layouts ([`4d1b2cf`](https://github.com/friskipradana/y-panel/commit/4d1b2cf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.3...v1.83.4

## [1.83.3] - 2026-11-13

Restrict licensing scope to reneo-crm and update UI tables.

### Perbaikan
- **app-licenses:** Restrict licensing scope to reneo-crm and update UI tables ([`ebeea53`](https://github.com/friskipradana/y-panel/commit/ebeea53))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.2...v1.83.3

## [1.83.2] - 2026-11-13

Refine app discovery and license UI presentation.

### Peningkatan
- **app-licenses:** Refine app discovery and license UI presentation ([`af5b614`](https://github.com/friskipradana/y-panel/commit/af5b614))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.1...v1.83.2

## [1.83.1] - 2026-11-13

Implement full license management system.

### Fitur baru
- **app-licenses:** Implement full license management system ([`19cad75`](https://github.com/friskipradana/y-panel/commit/19cad75))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.83.0...v1.83.1

## [1.83.0] - 2026-11-13

4 perubahan, utamanya add plans and invoice order endpoints, active methods, and enhanced UI tabs.

### Fitur baru
- **app-licenses:** Add plans and invoice order endpoints, active methods, and enhanced UI tabs ([`39fee21`](https://github.com/friskipradana/y-panel/commit/39fee21))
- **app-licenses:** Implement centralized application license manager window and renewal system ([`9cbcb5d`](https://github.com/friskipradana/y-panel/commit/9cbcb5d))
- **db:** Add schema for application license plans and orders ([`dab4747`](https://github.com/friskipradana/y-panel/commit/dab4747))

### Peningkatan
- **ui:** Refine license window iconography and feature badges ([`3990172`](https://github.com/friskipradana/y-panel/commit/3990172))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.8...v1.83.0

## [1.82.8] - 2026-11-13

Implement view mode switching across multiple windows.

### Fitur baru
- **ui:** Implement view mode switching across multiple windows ([`458eae6`](https://github.com/friskipradana/y-panel/commit/458eae6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.7...v1.82.8

## [1.82.7] - 2026-11-13

Improve path normalization and slug handling.

### Peningkatan
- **app-catalog:** Improve path normalization and slug handling ([`44c78ae`](https://github.com/friskipradana/y-panel/commit/44c78ae))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.6...v1.82.7

## [1.82.6] - 2026-11-13

Implement role-based access control and enhanced tunnel management.

### Fitur baru
- **ui:** Implement role-based access control and enhanced tunnel management ([`510c5f1`](https://github.com/friskipradana/y-panel/commit/510c5f1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.5...v1.82.6

## [1.82.5] - 2026-11-13

Improve asset handling and audio context management.

### Peningkatan
- Improve asset handling and audio context management ([`18cce1b`](https://github.com/friskipradana/y-panel/commit/18cce1b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.4...v1.82.5

## [1.82.4] - 2026-11-13

2 perubahan, utamanya enhance desktop localization and update reliability.

### Fitur baru
- **ui:** Enhance desktop localization and update reliability ([`2de9284`](https://github.com/friskipradana/y-panel/commit/2de9284))

### Perbaikan
- **api:** Escape regex slashes in proxy shim template ([`87131d9`](https://github.com/friskipradana/y-panel/commit/87131d9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.3...v1.82.4

## [1.82.3] - 2026-11-13

Implement app gateway proxy and slug-based routing.

### Fitur baru
- **api:** Implement app gateway proxy and slug-based routing ([`6e19198`](https://github.com/friskipradana/y-panel/commit/6e19198))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.2...v1.82.3

## [1.82.2] - 2026-11-13

2 perubahan, utamanya implement category filtering bar in app catalog.

### Fitur baru
- **ui:** Implement category filtering bar in app catalog ([`ea5c59c`](https://github.com/friskipradana/y-panel/commit/ea5c59c))

### Peningkatan
- **ui:** Standardize app catalog section titles ([`0839562`](https://github.com/friskipradana/y-panel/commit/0839562))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.1...v1.82.2

## [1.82.1] - 2026-11-13

3 perubahan, utamanya add loading state to IconButton and improve action feedback.

### Fitur baru
- **ui:** Add loading state to IconButton and improve action feedback ([`e1a3249`](https://github.com/friskipradana/y-panel/commit/e1a3249))

### Perbaikan
- **app-catalog:** Expand uptime-kuma versions and improve upgrade logic ([`16d2d97`](https://github.com/friskipradana/y-panel/commit/16d2d97))

### Peningkatan
- **app-catalog:** Update uptime-kuma image and version availability ([`73e32f6`](https://github.com/friskipradana/y-panel/commit/73e32f6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.82.0...v1.82.1

## [1.82.0] - 2026-11-12

2 perubahan, utamanya implement catalog app quota management.

### Fitur baru
- **hosting:** Implement catalog app quota management ([`741c527`](https://github.com/friskipradana/y-panel/commit/741c527))

### Peningkatan
- **app-catalog:** Improve docker deployment and app configuration ([`4997f2e`](https://github.com/friskipradana/y-panel/commit/4997f2e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.81.4...v1.82.0

## [1.81.4] - 2026-11-12

Add app version management and upgrade capability.

### Fitur baru
- **app-catalog:** Add app version management and upgrade capability ([`5a26658`](https://github.com/friskipradana/y-panel/commit/5a26658))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.81.3...v1.81.4

## [1.81.3] - 2026-11-12

Modularize views and improve proxy rewriting.

### Peningkatan
- **app-catalog:** Modularize views and improve proxy rewriting ([`ef191fc`](https://github.com/friskipradana/y-panel/commit/ef191fc))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.81.2...v1.81.3

## [1.81.2] - 2026-11-12

Enhance app installation and management capabilities.

### Fitur baru
- **app-catalog:** Enhance app installation and management capabilities ([`c49bb63`](https://github.com/friskipradana/y-panel/commit/c49bb63))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.81.1...v1.81.2

## [1.81.1] - 2026-11-12

Expand icon glyph and color token mappings.

### Peningkatan
- **ui:** Expand icon glyph and color token mappings ([`1980dd8`](https://github.com/friskipradana/y-panel/commit/1980dd8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.81.0...v1.81.1

## [1.81.0] - 2026-11-12

2 perubahan, utamanya implement application catalog and installed apps management.

### Fitur baru
- **app-catalog:** Implement application catalog and installed apps management ([`232eb60`](https://github.com/friskipradana/y-panel/commit/232eb60))

### Peningkatan
- **app-catalog:** Improve UI components and fix container property access ([`6e8c69e`](https://github.com/friskipradana/y-panel/commit/6e8c69e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.10...v1.81.0

## [1.80.10] - 2026-11-12

4 perubahan, utamanya implement color theme selection and custom accent colors.

### Fitur baru
- **desktop:** Restrict email window access to superadmins ([`61a57e8`](https://github.com/friskipradana/y-panel/commit/61a57e8))
- **ui:** Implement color theme selection and custom accent colors ([`206326e`](https://github.com/friskipradana/y-panel/commit/206326e))

### Perbaikan
- **settings:** Tighten authorization checks for sensitive settings hooks and tabs ([`33e229a`](https://github.com/friskipradana/y-panel/commit/33e229a))

### Peningkatan
- **desktop:** Add docs window to superadmin restricted kinds ([`21bbf02`](https://github.com/friskipradana/y-panel/commit/21bbf02))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.9...v1.80.10

## [1.80.9] - 2026-11-12

Redesign toolbar and hud components for better consistency.

### Peningkatan
- **kvm:** Redesign toolbar and hud components for better consistency ([`7a5fd21`](https://github.com/friskipradana/y-panel/commit/7a5fd21))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.8...v1.80.9

## [1.80.8] - 2026-11-12

Remove wallpaper upload and custom background settings.

### Peningkatan
- **ui:** Remove wallpaper upload and custom background settings ([`995372b`](https://github.com/friskipradana/y-panel/commit/995372b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.7...v1.80.8

## [1.80.7] - 2026-11-12

Implement secure token-based access and enhanced UI controls.

### Fitur baru
- **kvm:** Implement secure token-based access and enhanced UI controls ([`d856895`](https://github.com/friskipradana/y-panel/commit/d856895))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.6...v1.80.7

## [1.80.6] - 2026-11-12

Improve Linux PTY attribute handling and systemd-run support.

### Perbaikan
- **terminal:** Improve Linux PTY attribute handling and systemd-run support ([`3ba75e7`](https://github.com/friskipradana/y-panel/commit/3ba75e7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.5...v1.80.6

## [1.80.5] - 2026-11-12

Restructure KVM management and improve cross-platform support.

### Peningkatan
- **kvm:** Restructure KVM management and improve cross-platform support ([`efac90f`](https://github.com/friskipradana/y-panel/commit/efac90f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.4...v1.80.5

## [1.80.4] - 2026-11-11

Implement retry logic for x11vnc startup with multiple auth methods.

### Fitur baru
- **httpserver:** Implement retry logic for x11vnc startup with multiple auth methods ([`6cffeb4`](https://github.com/friskipradana/y-panel/commit/6cffeb4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.3...v1.80.4

## [1.80.3] - 2026-11-11

Trim and assign server error messages to response error.

### Perbaikan
- **api:** Trim and assign server error messages to response error ([`b786f60`](https://github.com/friskipradana/y-panel/commit/b786f60))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.2...v1.80.3

## [1.80.2] - 2026-11-11

Improve lifecycle management and concurrency safety.

### Peningkatan
- **httpserver:** Improve lifecycle management and concurrency safety ([`3fc15d7`](https://github.com/friskipradana/y-panel/commit/3fc15d7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.1...v1.80.2

## [1.80.1] - 2026-11-11

Implement non-blocking Linux & container accounting.

### Fitur baru
- **accountusage:** Implement non-blocking Linux & container accounting ([`42f65d7`](https://github.com/friskipradana/y-panel/commit/42f65d7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.80.0...v1.80.1

## [1.80.0] - 2026-11-11

2 perubahan, utamanya correct HTTP status codes and add command timeouts.

### Perbaikan
- **api:** Correct HTTP status codes and add command timeouts ([`d5f7b7a`](https://github.com/friskipradana/y-panel/commit/d5f7b7a))

### Performa
- **runtime:** Implement non-blocking telemetry and optimized polling ([`56bd6a5`](https://github.com/friskipradana/y-panel/commit/56bd6a5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.79.1...v1.80.0

## [1.79.1] - 2026-11-11

Add automated x11vnc management and terminal improvements.

### Fitur baru
- **kvm:** Add automated x11vnc management and terminal improvements ([`6c6f9be`](https://github.com/friskipradana/y-panel/commit/6c6f9be))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.79.0...v1.79.1

## [1.79.0] - 2026-11-11

3 perubahan, utamanya add remote desktop access via noVNC.

### Fitur baru
- **kvm:** Add remote desktop access via noVNC ([`fdb0e7b`](https://github.com/friskipradana/y-panel/commit/fdb0e7b))

### Peningkatan
- **ui:** Implement GNOME-inspired settings layout and primitives ([`c4b8300`](https://github.com/friskipradana/y-panel/commit/c4b8300))
- **ui:** Redesign settings interface and enhance terminal usability ([`1c83b82`](https://github.com/friskipradana/y-panel/commit/1c83b82))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.78.0...v1.79.0

## [1.78.0] - 2026-11-11

Implement session persistence and history replay.

### Fitur baru
- **terminal:** Implement session persistence and history replay ([`4973fd5`](https://github.com/friskipradana/y-panel/commit/4973fd5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.5...v1.78.0

## [1.77.5] - 2026-11-05

Improve mobile responsiveness and localization.

### Lainnya
- **speedtest:** Improve mobile responsiveness and localization ([`adef4b0`](https://github.com/friskipradana/y-panel/commit/adef4b0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.4...v1.77.5

## [1.77.4] - 2026-11-05

Support recreation of standalone containers and compose detection.

### Fitur baru
- **docker:** Support recreation of standalone containers and compose detection ([`95eedcf`](https://github.com/friskipradana/y-panel/commit/95eedcf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.3...v1.77.4

## [1.77.3] - 2026-11-05

Add database engine upgrade capability.

### Fitur baru
- **database:** Add database engine upgrade capability ([`08605e5`](https://github.com/friskipradana/y-panel/commit/08605e5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.2...v1.77.3

## [1.77.2] - 2026-11-05

Enhance container inspection and management.

### Fitur baru
- **docker:** Enhance container inspection and management ([`2a94598`](https://github.com/friskipradana/y-panel/commit/2a94598))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.1...v1.77.2

## [1.77.1] - 2026-11-04

2 perubahan, utamanya expand search criteria and improve message metadata visibility.

### Fitur baru
- **email:** Expand search criteria and improve message metadata visibility ([`0d07dfd`](https://github.com/friskipradana/y-panel/commit/0d07dfd))

### Lainnya
- **email:** Enhance inbox interface and user experience ([`2dfcd7a`](https://github.com/friskipradana/y-panel/commit/2dfcd7a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.77.0...v1.77.1

## [1.77.0] - 2026-11-04

Implement email inbox management and IMAP synchronization.

### Fitur baru
- **email:** Implement email inbox management and IMAP synchronization ([`4c3741f`](https://github.com/friskipradana/y-panel/commit/4c3741f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.6...v1.77.0

## [1.76.6] - 2026-11-04

Support SMTP sender and reply-to headers.

### Perbaikan
- **email:** Support SMTP sender and reply-to headers ([`91fa618`](https://github.com/friskipradana/y-panel/commit/91fa618))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.5...v1.76.6

## [1.76.5] - 2026-11-04

Implement HTML email templates with embedded branding.

### Fitur baru
- **email:** Implement HTML email templates with embedded branding ([`0294976`](https://github.com/friskipradana/y-panel/commit/0294976))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.4...v1.76.5

## [1.76.4] - 2026-11-04

Implement draft state to preserve form data.

### Peningkatan
- **email:** Implement draft state to preserve form data ([`f8fe316`](https://github.com/friskipradana/y-panel/commit/f8fe316))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.3...v1.76.4

## [1.76.3] - 2026-11-04

Add warning for Cloudflare Worker outbound limitations.

### Fitur baru
- **email:** Add warning for Cloudflare Worker outbound limitations ([`25a4d39`](https://github.com/friskipradana/y-panel/commit/25a4d39))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.2...v1.76.3

## [1.76.2] - 2026-11-04

Implement email service logs and enhanced DNS lookup.

### Fitur baru
- **email:** Implement email service logs and enhanced DNS lookup ([`4cb67e3`](https://github.com/friskipradana/y-panel/commit/4cb67e3))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.1...v1.76.2

## [1.76.1] - 2026-11-04

Improve settings UI layout and integrate save bar.

### Peningkatan
- **email:** Improve settings UI layout and integrate save bar ([`1fd0d00`](https://github.com/friskipradana/y-panel/commit/1fd0d00))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.76.0...v1.76.1

## [1.76.0] - 2026-11-04

6 perubahan, utamanya implement email server management and email window.

### Fitur baru
- **agents:** Add project-memory skill for codebase architectural knowledge ([`13e82ca`](https://github.com/friskipradana/y-panel/commit/13e82ca))
- **email:** Implement email server management and email window ([`2a769ee`](https://github.com/friskipradana/y-panel/commit/2a769ee))
- **ui:** Enhance mobile responsiveness and desktop-mobile parity ([`aaaa566`](https://github.com/friskipradana/y-panel/commit/aaaa566))

### Perbaikan
- **network:** Stabilize WebSocket connections and proxy error handling ([`ef6858e`](https://github.com/friskipradana/y-panel/commit/ef6858e))

### Peningkatan
- **terminal:** Modularize terminal component and add touch selection ([`5dc1804`](https://github.com/friskipradana/y-panel/commit/5dc1804))
- **ui:** Optimize component architecture and styling system ([`9372a72`](https://github.com/friskipradana/y-panel/commit/9372a72))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.75.4...v1.76.0

## [1.75.4] - 2026-10-30

A new install failed at migration 41, because the migrations ran before the agent bootstrap made managed_databases, docs.is_public and user_quotas.max_databases.

### Perbaikan
- **database:** A new install failed at migration 41, because the migrations ran before the agent bootstrap made managed_databases, docs.is_public and user_quotas.max_databases ([`cfb037e`](https://github.com/friskipradana/y-panel/commit/cfb037e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.75.3...v1.75.4

## [1.75.3] - 2026-10-30

The demo account has no Settings window, so it is told that instead of getting a button that does nothing.

### Perbaikan
- **cloudflare:** The demo account has no Settings window, so it is told that instead of getting a button that does nothing ([`b0fb042`](https://github.com/friskipradana/y-panel/commit/b0fb042))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.75.2...v1.75.3

## [1.75.2] - 2026-10-30

An account without a token is sent to Settings > Cloudflare with a button, instead of to a Profile menu that no longer has it.

### Perbaikan
- **cloudflare:** An account without a token is sent to Settings > Cloudflare with a button, instead of to a Profile menu that no longer has it ([`5683b58`](https://github.com/friskipradana/y-panel/commit/5683b58))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.75.1...v1.75.2

## [1.75.1] - 2026-10-27

Retry the NDT7 fake-server test when a Windows runner has no local port free, so the installer build is not blocked by it.

### Pemeliharaan
- **speed:** Retry the NDT7 fake-server test when a Windows runner has no local port free, so the installer build is not blocked by it ([`c865c27`](https://github.com/friskipradana/y-panel/commit/c865c27))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.75.0...v1.75.1

## [1.75.0] - 2026-10-27

The WhatsApp runtime (WAHA) is shown like a database control in the container list, with an update button that makes its container again from the newest image.

### Fitur baru
- **docker:** The WhatsApp runtime (WAHA) is shown like a database control in the container list, with an update button that makes its container again from the newest image ([`b778e69`](https://github.com/friskipradana/y-panel/commit/b778e69))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.74.0...v1.75.0

## [1.74.0] - 2026-10-27

3 perubahan, utamanya a Firewall window for ufw (rules, listening ports, default policy and log), with a check before a change that could lock the owner out; rewrite the README and add a detailed architecture document.

### Fitur baru
- **firewall:** A Firewall window for ufw (rules, listening ports, default policy and log), with a check before a change that could lock the owner out; rewrite the README and add a detailed architecture document ([`3bb5959`](https://github.com/friskipradana/y-panel/commit/3bb5959))

### Dokumentasi
- Update README with new branding and feature overview ([`5c5d300`](https://github.com/friskipradana/y-panel/commit/5c5d300))
- **arch:** Add system architecture documentation and refine README ([`65b95b5`](https://github.com/friskipradana/y-panel/commit/65b95b5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.73.0...v1.74.0

## [1.73.0] - 2026-10-25

2 perubahan, utamanya add SpeedtestWindow component and SpeedServerPicker UI.

### Fitur baru
- Add SpeedtestWindow component and SpeedServerPicker UI ([`e4bfb85`](https://github.com/friskipradana/y-panel/commit/e4bfb85))
- Add General tab and associated primitives, cards, and constants for settings window ([`0d08fa2`](https://github.com/friskipradana/y-panel/commit/0d08fa2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.72.2...v1.73.0

## [1.72.2] - 2026-10-25

4 perubahan, utamanya add SettingsNav component for mobile-friendly tab and group navigation.

### Fitur baru
- Add SettingsNav component for mobile-friendly tab and group navigation ([`6194281`](https://github.com/friskipradana/y-panel/commit/6194281))
- Add hosting and settings windows with styling and localization support ([`054ae4e`](https://github.com/friskipradana/y-panel/commit/054ae4e))
- Add window chrome SCSS module and settings navigation component ([`6cccde2`](https://github.com/friskipradana/y-panel/commit/6cccde2))
- Add FileToolbar component for file manager navigation and actions ([`0e6e186`](https://github.com/friskipradana/y-panel/commit/0e6e186))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.72.1...v1.72.2

## [1.72.1] - 2026-10-25

Comment out token creation section in ApiTokensTab.

### Peningkatan
- **ui:** Comment out token creation section in ApiTokensTab ([`33768ec`](https://github.com/friskipradana/y-panel/commit/33768ec))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.72.0...v1.72.1

## [1.72.0] - 2026-10-25

18 perubahan, utamanya add shared UI components stylesheet and system logs window component.

### Fitur baru
- Add shared UI components stylesheet and system logs window component ([`43221b6`](https://github.com/friskipradana/y-panel/commit/43221b6))
- Add SystemLogsWindow component for viewing and filtering service logs ([`28d7255`](https://github.com/friskipradana/y-panel/commit/28d7255))
- Add Indonesian localization and SystemLogsWindow component ([`1b879ce`](https://github.com/friskipradana/y-panel/commit/1b879ce))
- Add user management window components and docker styling module ([`4538da0`](https://github.com/friskipradana/y-panel/commit/4538da0))
- Add docker module stylesheet with deployment steps and workstation layout styles ([`56cb77e`](https://github.com/friskipradana/y-panel/commit/56cb77e))
- Add SystemWindow component for system monitoring and overview ([`c7420fd`](https://github.com/friskipradana/y-panel/commit/c7420fd))
- Add Docker module SCSS styles for deployment steps and workstation layout ([`803fce2`](https://github.com/friskipradana/y-panel/commit/803fce2))
- Add system list view and IP address components for SystemWindow ([`8b404d9`](https://github.com/friskipradana/y-panel/commit/8b404d9))
- Add TunnelModals component, SCSS modules, and SystemWindow component ([`9dd5f6e`](https://github.com/friskipradana/y-panel/commit/9dd5f6e))
- Add TunnelModals component for managing DNS records, domains, and profiles ([`5f4d588`](https://github.com/friskipradana/y-panel/commit/5f4d588))
- Add reusable Select component with search and portal dropdown support ([`62cef84`](https://github.com/friskipradana/y-panel/commit/62cef84))
- Add windows and cloudflare SCSS module stylesheets ([`bf7e725`](https://github.com/friskipradana/y-panel/commit/bf7e725))
- Add Cloudflare tunnels scope component, modals, styles, and locales ([`2e4b645`](https://github.com/friskipradana/y-panel/commit/2e4b645))
- Add SCSS styles for Docker workstation module and deployment UI components ([`c05c1ab`](https://github.com/friskipradana/y-panel/commit/c05c1ab))
- Add SCSS styles for Docker management and deployment modules ([`14e92af`](https://github.com/friskipradana/y-panel/commit/14e92af))
- Add DatabaseWindow, DocsWindow, and UsersWindow components ([`af109a1`](https://github.com/friskipradana/y-panel/commit/af109a1))
- Add docker module SCSS styles and projects toolbar component ([`c923ae1`](https://github.com/friskipradana/y-panel/commit/c923ae1))
- Add SCSS module for Docker UI components and workstation layouts ([`8ff7612`](https://github.com/friskipradana/y-panel/commit/8ff7612))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.5...v1.72.0

## [1.71.5] - 2026-10-25

3 perubahan, utamanya add TunnelsToolbar, Docker styles, FilterMenu, and Select UI components.

### Fitur baru
- Add TunnelsToolbar, Docker styles, FilterMenu, and Select UI components ([`1259a6b`](https://github.com/friskipradana/y-panel/commit/1259a6b))
- Add docker module scss styles for workstation layout and deployment UI ([`107c702`](https://github.com/friskipradana/y-panel/commit/107c702))
- Add docker window SCSS module and DockerToolbar component ([`709fde5`](https://github.com/friskipradana/y-panel/commit/709fde5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.4...v1.71.5

## [1.71.4] - 2026-10-25

The connection dialog follows the domain the panel is opened at, with the explanation in an info button instead of boxes.

### Perbaikan
- **databases:** The connection dialog follows the domain the panel is opened at, with the explanation in an info button instead of boxes ([`793c107`](https://github.com/friskipradana/y-panel/commit/793c107))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.3...v1.71.4

## [1.71.3] - 2026-10-25

The connection dialog of a database open to addresses always shows the address to use from outside, with a placeholder when the server has no public IP of its own.

### Perbaikan
- **databases:** The connection dialog of a database open to addresses always shows the address to use from outside, with a placeholder when the server has no public IP of its own ([`706ebaf`](https://github.com/friskipradana/y-panel/commit/706ebaf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.2...v1.71.3

## [1.71.2] - 2026-10-25

A window squeezed by a narrow screen gets its size back when the screen is wide again.

### Perbaikan
- **windows:** A window squeezed by a narrow screen gets its size back when the screen is wide again ([`86c2858`](https://github.com/friskipradana/y-panel/commit/86c2858))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.1...v1.71.2

## [1.71.1] - 2026-10-25

Also remove the oldest Portainer sidecar, ui-panel-portainer, and say in the README that Reneo no longer uses Portainer.

### Perbaikan
- **installer:** Also remove the oldest Portainer sidecar, ui-panel-portainer, and say in the README that Reneo no longer uses Portainer ([`c630bb4`](https://github.com/friskipradana/y-panel/commit/c630bb4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.71.0...v1.71.1

## [1.71.0] - 2026-10-24

13 perubahan, utamanya add system window components and SCSS styles for y-panel UI.

### Fitur baru
- Add system window components and SCSS styles for y-panel UI ([`5efaea2`](https://github.com/friskipradana/y-panel/commit/5efaea2))
- Add UI components, Select component, TunnelsScope view, and Cloudflare styles ([`41115f0`](https://github.com/friskipradana/y-panel/commit/41115f0))
- Add docker and cloudflare tunnel UI components and styles ([`139b93c`](https://github.com/friskipradana/y-panel/commit/139b93c))
- Add widgets window, list table component, and state UI helpers ([`719ee5e`](https://github.com/friskipradana/y-panel/commit/719ee5e))
- Add WidgetsWindow component, localization files, and window management store ([`abb3fe3`](https://github.com/friskipradana/y-panel/commit/abb3fe3))
- Add Docker workstation SCSS styles, UserRow component, and window store ([`9a33f38`](https://github.com/friskipradana/y-panel/commit/9a33f38))
- Implement Zustand window store for state management and window operations ([`d499dc1`](https://github.com/friskipradana/y-panel/commit/d499dc1))
- Add DesktopContextMenu component for desktop icon and layout controls ([`fc4c8aa`](https://github.com/friskipradana/y-panel/commit/fc4c8aa))
- Add DesktopContextMenu component and centralized z-index layers configuration ([`68997d5`](https://github.com/friskipradana/y-panel/commit/68997d5))
- Implement desktop shell with taskbar, context menu, and main workspace components ([`4268df9`](https://github.com/friskipradana/y-panel/commit/4268df9))
- Add taskbar, desktop, and desktop context menu components ([`ad0be9f`](https://github.com/friskipradana/y-panel/commit/ad0be9f))
- Add design token variables and Dock component implementation ([`c04418f`](https://github.com/friskipradana/y-panel/commit/c04418f))
- "reorganize pages into feature folders" -m "- Move LandingPage, McpGuidePage, OrderPage, DesktopPage, LoginPage, ArticlesPage, DatabaseAdminPage, and InstallPage into dedicated subfolders" -m "- Update lazy route import paths in router/index.tsx ([`8963403`](https://github.com/friskipradana/y-panel/commit/8963403))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.70.0...v1.71.0

## [1.70.0] - 2026-10-24

2 perubahan, utamanya add AppIcon component for rendering window and application icons with Fluent UI.

### Fitur baru
- Add AppIcon component for rendering window and application icons with Fluent UI ([`fa18d5a`](https://github.com/friskipradana/y-panel/commit/fa18d5a))
- Add AppIcon component for rendering mapped FluentUI icons with custom colors and sizes ([`8055198`](https://github.com/friskipradana/y-panel/commit/8055198))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.69.0...v1.70.0

## [1.69.0] - 2026-10-24

The agent puts the firewall rules of a database back when something removes them, and the connection dialog shows the address to use from outside.

### Fitur baru
- **databases:** The agent puts the firewall rules of a database back when something removes them, and the connection dialog shows the address to use from outside ([`ded8d3b`](https://github.com/friskipradana/y-panel/commit/ded8d3b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.68.1...v1.69.0

## [1.68.1] - 2026-10-24

One access change at a time, and a failed change brings the database back as it was; test the access columns against PostgreSQL.

### Perbaikan
- **databases:** One access change at a time, and a failed change brings the database back as it was; test the access columns against PostgreSQL ([`23c459c`](https://github.com/friskipradana/y-panel/commit/23c459c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.68.0...v1.68.1

## [1.68.0] - 2026-10-24

Open the web ports in ufw when it is active, and show the state of ufw next to the proxy switch.

### Fitur baru
- **public-ip:** Open the web ports in ufw when it is active, and show the state of ufw next to the proxy switch ([`16d8c8e`](https://github.com/friskipradana/y-panel/commit/16d8c8e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.67.1...v1.68.0

## [1.67.1] - 2026-10-24

A database open to listed addresses is never published before its firewall rules, and the installer sets iptables up.

### Perbaikan
- **databases:** A database open to listed addresses is never published before its firewall rules, and the installer sets iptables up ([`05f2539`](https://github.com/friskipradana/y-panel/commit/05f2539))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.67.0...v1.67.1

## [1.67.0] - 2026-10-24

Access settings per database, localhost only or a list of allowed IPs.

### Fitur baru
- **databases:** Access settings per database, localhost only or a list of allowed IPs ([`6727abd`](https://github.com/friskipradana/y-panel/commit/6727abd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.66.2...v1.67.0

## [1.66.2] - 2026-10-24

A sticky note is titled by its first line.

### Perbaikan
- **widgets:** A sticky note is titled by its first line ([`36a0895`](https://github.com/friskipradana/y-panel/commit/36a0895))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.66.1...v1.66.2

## [1.66.1] - 2026-10-24

Install command now uses panel.reneo.my.id/install.

### Dokumentasi
- Install command now uses panel.reneo.my.id/install ([`c7b1f87`](https://github.com/friskipradana/y-panel/commit/c7b1f87))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.66.0...v1.66.1

## [1.66.0] - 2026-10-24

Sticky notes as one widget per note, with list and new-note buttons in the header.

### Fitur baru
- **widgets:** Sticky notes as one widget per note, with list and new-note buttons in the header ([`fb6246c`](https://github.com/friskipradana/y-panel/commit/fb6246c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.65.1...v1.66.0

## [1.65.1] - 2026-10-22

Add legal page, i18n locales, HTTP server implementation, and core views.

### Fitur baru
- Add legal page, i18n locales, HTTP server implementation, and core views ([`3ea2cbb`](https://github.com/friskipradana/y-panel/commit/3ea2cbb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.65.0...v1.65.1

## [1.65.0] - 2026-10-22

Own install, build and start commands (Node, Bun, pnpm, Yarn), encrypted variables, rebuild, and a Fullstack type of several processes on one address.

### Fitur baru
- **projects:** Own install, build and start commands (Node, Bun, pnpm, Yarn), encrypted variables, rebuild, and a Fullstack type of several processes on one address ([`7b4e41a`](https://github.com/friskipradana/y-panel/commit/7b4e41a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.64.1...v1.65.0

## [1.64.1] - 2026-10-22

Download from the File Manager no longer goes to /undefined/api, and the project upload has a real file picker.

### Perbaikan
- Download from the File Manager no longer goes to /undefined/api, and the project upload has a real file picker ([`93e3432`](https://github.com/friskipradana/y-panel/commit/93e3432))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.64.0...v1.64.1

## [1.64.0] - 2026-10-22

Tables fold by their own width in any window, a narrow bar wraps, and the hosting summary shows orders and what is for sale.

### Fitur baru
- **ui:** Tables fold by their own width in any window, a narrow bar wraps, and the hosting summary shows orders and what is for sale ([`4b69f59`](https://github.com/friskipradana/y-panel/commit/4b69f59))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.63.1...v1.64.0

## [1.63.1] - 2026-10-22

Hosting & Pembayaran has one side menu like Settings instead of two rows of tabs, and no sideways scroll.

### Perbaikan
- **ui:** Hosting & Pembayaran has one side menu like Settings instead of two rows of tabs, and no sideways scroll ([`f124a2f`](https://github.com/friskipradana/y-panel/commit/f124a2f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.63.0...v1.63.1

## [1.63.0] - 2026-10-22

Hosting and Payments leave Settings and become one window, Hosting & Pembayaran.

### Fitur baru
- **ui:** Hosting and Payments leave Settings and become one window, Hosting & Pembayaran ([`e2a1ac1`](https://github.com/friskipradana/y-panel/commit/e2a1ac1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.62.1...v1.63.0

## [1.62.1] - 2026-10-22

The outline button has the same background and hover as the buttons of the Docker bar.

### Peningkatan
- **ui:** The outline button has the same background and hover as the buttons of the Docker bar ([`a6005a0`](https://github.com/friskipradana/y-panel/commit/a6005a0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.62.0...v1.62.1

## [1.62.0] - 2026-10-22

Buttons, fields, selects and search of the kit take the control size of the Docker window everywhere.

### Peningkatan
- **ui:** Buttons, fields, selects and search of the kit take the control size of the Docker window everywhere ([`35e8c4a`](https://github.com/friskipradana/y-panel/commit/35e8c4a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.61.0...v1.62.0

## [1.61.0] - 2026-10-22

A promo price on a plan until a date, for new orders, renewals or both, optionally exclusive of vouchers and other discounts.

### Fitur baru
- **hosting:** A promo price on a plan until a date, for new orders, renewals or both, optionally exclusive of vouchers and other discounts ([`fdfad8e`](https://github.com/friskipradana/y-panel/commit/fdfad8e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.60.0...v1.61.0

## [1.60.0] - 2026-10-22

Reneo seed-plans, and the CLI and the agent maintenance commands are for root and superadmin only.

### Fitur baru
- **cli:** Reneo seed-plans, and the CLI and the agent maintenance commands are for root and superadmin only ([`b3ef8a0`](https://github.com/friskipradana/y-panel/commit/b3ef8a0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.59.0...v1.60.0

## [1.59.0] - 2026-10-22

Reneo status, start, logs, doctor, info, config and help.

### Fitur baru
- **cli:** Reneo status, start, logs, doctor, info, config and help ([`e13ba07`](https://github.com/friskipradana/y-panel/commit/e13ba07))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.58.0...v1.59.0

## [1.58.0] - 2026-10-22

20 perubahan, utamanya add Modules component to landing page with responsive grid and swipe views.

### Fitur baru
- Add Modules component to landing page with responsive grid and swipe views ([`532b2f5`](https://github.com/friskipradana/y-panel/commit/532b2f5))
- Add English and Indonesian localization files and Modules landing page component ([`8d23aab`](https://github.com/friskipradana/y-panel/commit/8d23aab))
- Add Modules component to landing page with categorized feature lists ([`181102c`](https://github.com/friskipradana/y-panel/commit/181102c))
- Add Modules component to landing page with categorized module lists and responsive tabs ([`1f9ff99`](https://github.com/friskipradana/y-panel/commit/1f9ff99))
- Add Philosophy landing page component with interactive etymology cards ([`4cec6af`](https://github.com/friskipradana/y-panel/commit/4cec6af))
- Add IsometricJourney component for interactive landing page roadmap timeline ([`28d6212`](https://github.com/friskipradana/y-panel/commit/28d6212))
- Add IsometricJourney component for interactive landing page timeline visualization ([`61772ac`](https://github.com/friskipradana/y-panel/commit/61772ac))
- Add IsometricJourney landing page component with interactive road map timeline ([`e24d549`](https://github.com/friskipradana/y-panel/commit/e24d549))
- Add IsometricJourney component with responsive serpentine road timeline and milestone pins ([`a9c3a0f`](https://github.com/friskipradana/y-panel/commit/a9c3a0f))
- Add IsometricJourney landing page timeline component ([`fea2ce3`](https://github.com/friskipradana/y-panel/commit/fea2ce3))
- Add IsometricJourney and Background components for landing page roadmap UI ([`5ee2182`](https://github.com/friskipradana/y-panel/commit/5ee2182))
- Add DesktopShowcase landing page component with interactive multi-window UI ([`f76e89c`](https://github.com/friskipradana/y-panel/commit/f76e89c))
- Add DesktopShowcase landing component with interactive windows and responsive layouts ([`1dbb35b`](https://github.com/friskipradana/y-panel/commit/1dbb35b))
- Add DesktopShowcase landing component with interactive window management UI ([`e4c9284`](https://github.com/friskipradana/y-panel/commit/e4c9284))
- Add DesktopShowcase landing component with interactive window management UI ([`c850dba`](https://github.com/friskipradana/y-panel/commit/c850dba))
- Add DesktopShowcase landing component with interactive windows ([`8f963f1`](https://github.com/friskipradana/y-panel/commit/8f963f1))
- Add LandingPage component for public application entry and overview ([`80141fb`](https://github.com/friskipradana/y-panel/commit/80141fb))
- Add landing page, copy block component, and tailwind configuration ([`7520cb3`](https://github.com/friskipradana/y-panel/commit/7520cb3))
- Add CopyBlock component and LandingPage view ([`347f182`](https://github.com/friskipradana/y-panel/commit/347f182))
- **locales,landing:** Add English and Indonesian locale files and Modules landing page component ([`488eb17`](https://github.com/friskipradana/y-panel/commit/488eb17))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.57.0...v1.58.0

## [1.57.0] - 2026-10-21

A Terminal button in the File Manager opens a terminal in the open folder.

### Fitur baru
- **files:** A Terminal button in the File Manager opens a terminal in the open folder ([`aa7a035`](https://github.com/friskipradana/y-panel/commit/aa7a035))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.56.2...v1.57.0

## [1.56.2] - 2026-10-21

A compose file that joins bridge, host or none as a network no longer fails with network-scoped aliases.

### Perbaikan
- **docker:** A compose file that joins bridge, host or none as a network no longer fails with network-scoped aliases ([`07cc78e`](https://github.com/friskipradana/y-panel/commit/07cc78e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.56.1...v1.56.2

## [1.56.1] - 2026-10-21

Icon-only buttons get accessible names, plan specs as a list instead of chips, drop unused gradient tokens.

### Perbaikan
- **ui:** Icon-only buttons get accessible names, plan specs as a list instead of chips, drop unused gradient tokens ([`6e59f92`](https://github.com/friskipradana/y-panel/commit/6e59f92))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.56.0...v1.56.1

## [1.56.0] - 2026-10-21

2 perubahan, utamanya zoom and copy in the code editor, zoom in the terminal.

### Fitur baru
- **mobile:** Zoom and copy in the code editor, zoom in the terminal ([`4d7c359`](https://github.com/friskipradana/y-panel/commit/4d7c359))

### Dokumentasi
- Component list for mobile zoom and copy ([`25a200f`](https://github.com/friskipradana/y-panel/commit/25a200f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.55.0...v1.56.0

## [1.55.0] - 2026-10-21

A button on each project opens the File Manager at its folder.

### Fitur baru
- **projects:** A button on each project opens the File Manager at its folder ([`33677a9`](https://github.com/friskipradana/y-panel/commit/33677a9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.54.0...v1.55.0

## [1.54.0] - 2026-10-21

Select and copy text in the terminal on a phone, and paste.

### Fitur baru
- **terminal:** Select and copy text in the terminal on a phone, and paste ([`f539a09`](https://github.com/friskipradana/y-panel/commit/f539a09))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.53.3...v1.54.0

## [1.53.3] - 2026-10-21

The example plans that were never edited move to the new prices.

### Fitur baru
- **hosting:** The example plans that were never edited move to the new prices ([`448f411`](https://github.com/friskipradana/y-panel/commit/448f411))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.53.2...v1.53.3

## [1.53.2] - 2026-10-21

An edit and redeploy that fails puts the old container back.

### Perbaikan
- **docker:** An edit and redeploy that fails puts the old container back ([`25e4254`](https://github.com/friskipradana/y-panel/commit/25e4254))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.53.1...v1.53.2

## [1.53.1] - 2026-10-21

Deploying on the bridge network no longer fails with network-scoped aliases.

### Perbaikan
- **docker:** Deploying on the bridge network no longer fails with network-scoped aliases ([`7221af5`](https://github.com/friskipradana/y-panel/commit/7221af5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.53.0...v1.53.1

## [1.53.0] - 2026-10-21

2 perubahan, utamanya upload files from the file manager.

### Fitur baru
- **files:** Upload files from the file manager ([`e5e5705`](https://github.com/friskipradana/y-panel/commit/e5e5705))

### Perbaikan
- **docker:** Editing and redeploying a container no longer fails on its own ports ([`bfebf26`](https://github.com/friskipradana/y-panel/commit/bfebf26))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.52.0...v1.53.0

## [1.52.0] - 2026-10-21

Development tools for every account without sudo (Node.js, Bun, pm2, pnpm, Yarn, uv), and an environment it can shape.

### Fitur baru
- **account:** Development tools for every account without sudo (Node.js, Bun, pm2, pnpm, Yarn, uv), and an environment it can shape ([`e831fbc`](https://github.com/friskipradana/y-panel/commit/e831fbc))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.51.1...v1.52.0

## [1.51.1] - 2026-10-21

Upload a RAR or a tar.gz, and upload source that is not built yet.

### Perbaikan
- **projects:** Upload a RAR or a tar.gz, and upload source that is not built yet ([`4dd9670`](https://github.com/friskipradana/y-panel/commit/4dd9670))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.51.0...v1.51.1

## [1.51.0] - 2026-10-21

Update an image or a container, with the real log of the download and the state of the container.

### Fitur baru
- **docker:** Update an image or a container, with the real log of the download and the state of the container ([`3303db6`](https://github.com/friskipradana/y-panel/commit/3303db6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.5...v1.51.0

## [1.50.5] - 2026-10-21

A window opened from the apps list is in front at once, and the dock icons can be seen on a light dock.

### Perbaikan
- **ui:** A window opened from the apps list is in front at once, and the dock icons can be seen on a light dock ([`cc92a48`](https://github.com/friskipradana/y-panel/commit/cc92a48))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.4...v1.50.5

## [1.50.4] - 2026-10-21

DBX opens the chosen database at once, for every account from one container, and is no longer open to everyone.

### Perbaikan
- **database:** DBX opens the chosen database at once, for every account from one container, and is no longer open to everyone ([`939bf4e`](https://github.com/friskipradana/y-panel/commit/939bf4e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.3...v1.50.4

## [1.50.3] - 2026-10-21

A listener phone that only tested shows as connected, and its key is read from more places.

### Perbaikan
- **payment:** A listener phone that only tested shows as connected, and its key is read from more places ([`4972763`](https://github.com/friskipradana/y-panel/commit/4972763))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.2...v1.50.3

## [1.50.2] - 2026-10-21

The public proxy stop test no longer fails when another test takes the freed port.

### Perbaikan
- **test:** The public proxy stop test no longer fails when another test takes the freed port ([`bb439bb`](https://github.com/friskipradana/y-panel/commit/bb439bb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.1...v1.50.2

## [1.50.1] - 2026-10-21

Preserve base path in dbx proxy and auto-start container on direct access.

### Perbaikan
- **database:** Preserve base path in dbx proxy and auto-start container on direct access ([`01276ea`](https://github.com/friskipradana/y-panel/commit/01276ea))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.50.0...v1.50.1

## [1.50.0] - 2026-10-21

Add DBX support and client choice modal between Adminer and DBX.

### Fitur baru
- **database:** Add DBX support and client choice modal between Adminer and DBX ([`95d7793`](https://github.com/friskipradana/y-panel/commit/95d7793))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.5...v1.50.0

## [1.49.5] - 2026-10-20

Revert "perf(site): no loading screen on the public pages".

### Lainnya
- Revert "perf(site): no loading screen on the public pages" ([`8a94b1c`](https://github.com/friskipradana/y-panel/commit/8a94b1c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.4...v1.49.5

## [1.49.4] - 2026-10-20

2 perubahan, utamanya no audio warning before the first touch, no white flash on reload.

### Perbaikan
- **ui:** No audio warning before the first touch, no white flash on reload ([`a58afc6`](https://github.com/friskipradana/y-panel/commit/a58afc6))

### Performa
- **site:** No loading screen on the public pages ([`f8535ff`](https://github.com/friskipradana/y-panel/commit/f8535ff))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.3...v1.49.4

## [1.49.3] - 2026-10-20

The first screen of the landing page loads far less: no desktop code, one part of one language, no blocking stylesheet, gzip from the agent.

### Performa
- **site:** The first screen of the landing page loads far less: no desktop code, one part of one language, no blocking stylesheet, gzip from the agent ([`192a85b`](https://github.com/friskipradana/y-panel/commit/192a85b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.2...v1.49.3

## [1.49.2] - 2026-10-20

A lighter landing page, AI-readable public pages, a tidier dock, direct clicks on windows behind, hosting examples sized for a small host.

### Fitur baru
- **site:** A lighter landing page, AI-readable public pages, a tidier dock, direct clicks on windows behind, hosting examples sized for a small host ([`8b9f0b1`](https://github.com/friskipradana/y-panel/commit/8b9f0b1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.1...v1.49.2

## [1.49.1] - 2026-10-20

Desktop icons follow the wallpaper, a toolbar size for Select, validity of the plan now and after, no remove on a locked widget.

### Perbaikan
- **ui:** Desktop icons follow the wallpaper, a toolbar size for Select, validity of the plan now and after, no remove on a locked widget ([`5ecdebd`](https://github.com/friskipradana/y-panel/commit/5ecdebd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.49.0...v1.49.1

## [1.49.0] - 2026-10-20

Plan upgrades, notices by plan with a verified WhatsApp number, plan expiry notice and a Profile window in the style of Settings.

### Fitur baru
- **account:** Plan upgrades, notices by plan with a verified WhatsApp number, plan expiry notice and a Profile window in the style of Settings ([`3e44f28`](https://github.com/friskipradana/y-panel/commit/3e44f28))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.48.0...v1.49.0

## [1.48.0] - 2026-10-20

2 perubahan, utamanya a compact lock screen without the card, the gradient avatar and the locked label.

### Fitur baru
- **lockscreen:** A compact lock screen without the card, the gradient avatar and the locked label ([`f829b66`](https://github.com/friskipradana/y-panel/commit/f829b66))
- **public:** Terms, privacy and FAQ pages, a flatter order flow with a confirmation, and a lighter login on phones ([`46ee16a`](https://github.com/friskipradana/y-panel/commit/46ee16a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.47.0...v1.48.0

## [1.47.0] - 2026-10-20

The story of the page is told in steps and tabs, with the homelab emphasis, the second tagline and a longer list of modules.

### Fitur baru
- **landing:** The story of the page is told in steps and tabs, with the homelab emphasis, the second tagline and a longer list of modules ([`026f337`](https://github.com/friskipradana/y-panel/commit/026f337))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.46.1...v1.47.0

## [1.46.1] - 2026-10-20

The texts of the landing page match what the page uses, and the keys nothing uses are removed.

### Perbaikan
- **i18n:** The texts of the landing page match what the page uses, and the keys nothing uses are removed ([`e01a322`](https://github.com/friskipradana/y-panel/commit/e01a322))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.46.0...v1.46.1

## [1.46.0] - 2026-10-20

Domains of buyers and of the seller can be served by Reneo, nginx or Apache, with or without Cloudflare.

### Fitur baru
- **hosting:** Domains of buyers and of the seller can be served by Reneo, nginx or Apache, with or without Cloudflare ([`9537acc`](https://github.com/friskipradana/y-panel/commit/9537acc))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.45.0...v1.46.0

## [1.45.0] - 2026-10-20

Serve domains straight from a public IP when the superadmin confirms the server has one.

### Fitur baru
- **hosting:** Serve domains straight from a public IP when the superadmin confirms the server has one ([`333a475`](https://github.com/friskipradana/y-panel/commit/333a475))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.44.0...v1.45.0

## [1.44.0] - 2026-10-19

Invoices, notice texts the seller can change, and an own notification bot as a plan feature.

### Fitur baru
- **hosting:** Invoices, notice texts the seller can change, and an own notification bot as a plan feature ([`03167e7`](https://github.com/friskipradana/y-panel/commit/03167e7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.43.0...v1.44.0

## [1.43.0] - 2026-10-19

The SSL check tells a missing quota from a missing permission, and a guide for enabling Cloudflare for SaaS.

### Fitur baru
- **hosting:** The SSL check tells a missing quota from a missing permission, and a guide for enabling Cloudflare for SaaS ([`773e4db`](https://github.com/friskipradana/y-panel/commit/773e4db))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.42.0...v1.43.0

## [1.42.0] - 2026-10-19

Renewing a plan asks how long and shows the new end date, the Cloudflare SSL check says why it fails, and settings read well on a phone.

### Fitur baru
- **hosting:** Renewing a plan asks how long and shows the new end date, the Cloudflare SSL check says why it fails, and settings read well on a phone ([`bb07a01`](https://github.com/friskipradana/y-panel/commit/bb07a01))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.41.0...v1.42.0

## [1.41.0] - 2026-10-19

Notices read clearly in both languages, and a buyer panel address serves no public site.

### Fitur baru
- **hosting:** Notices read clearly in both languages, and a buyer panel address serves no public site ([`0096c64`](https://github.com/friskipradana/y-panel/commit/0096c64))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.40.1...v1.41.0

## [1.40.1] - 2026-10-19

Orders stay when their account is deleted, and the search of the tables has the height of the other controls.

### Perbaikan
- **hosting:** Orders stay when their account is deleted, and the search of the tables has the height of the other controls ([`0991ba0`](https://github.com/friskipradana/y-panel/commit/0991ba0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.40.0...v1.40.1

## [1.40.0] - 2026-10-19

Orders, panel addresses, plans, vouchers and offered domains are tables with sorting and column filters.

### Fitur baru
- **hosting:** Orders, panel addresses, plans, vouchers and offered domains are tables with sorting and column filters ([`73b0fe7`](https://github.com/friskipradana/y-panel/commit/73b0fe7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.39.1...v1.40.0

## [1.39.1] - 2026-10-19

Toasts follow the light and dark theme and the update log reads in both themes.

### Perbaikan
- **ui:** Toasts follow the light and dark theme and the update log reads in both themes ([`fa58abe`](https://github.com/friskipradana/y-panel/commit/fa58abe))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.39.0...v1.39.1

## [1.39.0] - 2026-10-19

Discounts for long subscriptions and vouchers, an order form in steps with a review, a payment page with a check, and copy that reads the same in both languages.

### Fitur baru
- **hosting:** Discounts for long subscriptions and vouchers, an order form in steps with a review, a payment page with a check, and copy that reads the same in both languages ([`b6c38c9`](https://github.com/friskipradana/y-panel/commit/b6c38c9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.38.0...v1.39.0

## [1.38.0] - 2026-10-19

The seller lists the banks and e-wallets buyers pay to, and the order page shows the unique code, every way to pay and the stage of the order.

### Fitur baru
- **hosting:** The seller lists the banks and e-wallets buyers pay to, and the order page shows the unique code, every way to pay and the stage of the order ([`9b320c9`](https://github.com/friskipradana/y-panel/commit/9b320c9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.37.0...v1.38.0

## [1.37.0] - 2026-10-19

Listener phones come in any number, each with an API key the panel makes, and the app's own test and address are accepted.

### Fitur baru
- **payment:** Listener phones come in any number, each with an API key the panel makes, and the app's own test and address are accepted ([`2e440f8`](https://github.com/friskipradana/y-panel/commit/2e440f8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.36.0...v1.37.0

## [1.36.0] - 2026-10-19

Tools for notification channels, the queue, WhatsApp and Telegram of an account, and hosting plans, orders, domains and subdomains.

### Fitur baru
- **mcp:** Tools for notification channels, the queue, WhatsApp and Telegram of an account, and hosting plans, orders, domains and subdomains ([`0a7682f`](https://github.com/friskipradana/y-panel/commit/0a7682f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.35.0...v1.36.0

## [1.35.0] - 2026-10-19

WhatsApp notices go to a destination number each account chooses, and the WAHA dashboard domain dialog explains it goes through the panel.

### Fitur baru
- **notify:** WhatsApp notices go to a destination number each account chooses, and the WAHA dashboard domain dialog explains it goes through the panel ([`49be7a5`](https://github.com/friskipradana/y-panel/commit/49be7a5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.34.1...v1.35.0

## [1.34.1] - 2026-10-19

Changing a listener device that is not registered says so, and the Payments page is split into tabs and steps.

### Perbaikan
- **payment:** Changing a listener device that is not registered says so, and the Payments page is split into tabs and steps ([`de9f496`](https://github.com/friskipradana/y-panel/commit/de9f496))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.34.0...v1.34.1

## [1.34.0] - 2026-10-19

2 perubahan, utamanya a session waiting for a scan ends after 5 minutes or 3 new codes, and any session can be restarted.

### Fitur baru
- **notify:** A session waiting for a scan ends after 5 minutes or 3 new codes, and any session can be restarted ([`606666e`](https://github.com/friskipradana/y-panel/commit/606666e))
- **notify:** The WAHA dashboard address is made with the same tunnel dialog as a container or a project ([`d723991`](https://github.com/friskipradana/y-panel/commit/d723991))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.33.0...v1.34.0

## [1.33.0] - 2026-10-19

2 perubahan, utamanya the update progress shows the step, the installer log with a copy button, and a way back to it.

### Fitur baru
- **notify:** The WAHA dashboard opens for the superadmin only, from an address of its own, and the QR scan is laid out side by side ([`ce2351e`](https://github.com/friskipradana/y-panel/commit/ce2351e))
- **update:** The update progress shows the step, the installer log with a copy button, and a way back to it ([`50bc712`](https://github.com/friskipradana/y-panel/commit/50bc712))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.32.2...v1.33.0

## [1.32.2] - 2026-10-19

A WAHA container that is still booting is not shown as a failure, and a real failure shows why.

### Perbaikan
- **notify:** A WAHA container that is still booting is not shown as a failure, and a real failure shows why ([`d2f0f98`](https://github.com/friskipradana/y-panel/commit/d2f0f98))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.32.1...v1.32.2

## [1.32.1] - 2026-10-19

WAHA runs from the smaller GOWS image, shows why a pull fails, and every session acts with its own key.

### Perbaikan
- **notify:** WAHA runs from the smaller GOWS image, shows why a pull fails, and every session acts with its own key ([`1451e4a`](https://github.com/friskipradana/y-panel/commit/1451e4a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.32.0...v1.32.1

## [1.32.0] - 2026-10-19

3 perubahan, utamanya the Order button opens a form first, and the landing shows the panel address on the main domain.

### Fitur baru
- **order:** The Order button opens a form first, and the landing shows the panel address on the main domain ([`427e42b`](https://github.com/friskipradana/y-panel/commit/427e42b))

### Perbaikan
- **hosting:** The panel address comes with every plan, on a main domain, and does not use the plan's subdomains ([`c992e84`](https://github.com/friskipradana/y-panel/commit/c992e84))

### Dokumentasi
- **hosting:** Panel address, main domain, and the request form ([`c552347`](https://github.com/friskipradana/y-panel/commit/c552347))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.31.0...v1.32.0

## [1.31.0] - 2026-10-18

3 perubahan, utamanya whatsApp and Cloud cards, the buyer's number in the order form, and Telegram and WhatsApp in Profile.

### Fitur baru
- **notify:** WhatsApp through WAHA and Meta Cloud, notices to buyers, and answers from people ([`ab5a76f`](https://github.com/friskipradana/y-panel/commit/ab5a76f))
- **notify-ui:** WhatsApp and Cloud cards, the buyer's number in the order form, and Telegram and WhatsApp in Profile ([`16edb71`](https://github.com/friskipradana/y-panel/commit/16edb71))

### Dokumentasi
- **notify:** Stages 2 to 5, the proof with a real WAHA container, and how to test each channel ([`74d302c`](https://github.com/friskipradana/y-panel/commit/74d302c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.30.1...v1.31.0

## [1.30.1] - 2026-10-18

2 perubahan, utamanya switching windows is lighter, the hover header grows the whole widget, and View has its own icon.

### Perbaikan
- **desktop:** Switching windows is lighter, the hover header grows the whole widget, and View has its own icon ([`c9182b7`](https://github.com/friskipradana/y-panel/commit/c9182b7))
- **settings:** The Notifications tab has its labels back, and Settings reopens on the last tab after a refresh ([`79d3370`](https://github.com/friskipradana/y-panel/commit/79d3370))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.30.0...v1.30.1

## [1.30.0] - 2026-10-18

15 perubahan, utamanya the Notifications tab for Telegram, the queue and the alert thresholds.

### Fitur baru
- **hosting:** Order page, buyers' plan card, trials, own domains and token guide in the UI ([`e2eb645`](https://github.com/friskipradana/y-panel/commit/e2eb645))
- **hosting:** Orders, trials, reminders and buyers' own domains in the agent ([`8e45a72`](https://github.com/friskipradana/y-panel/commit/8e45a72))
- **notify:** A safe realtime queue, attack alerts that wait for a pattern, and Telegram ([`355ffa6`](https://github.com/friskipradana/y-panel/commit/355ffa6))
- **settings:** The Notifications tab for Telegram, the queue and the alert thresholds ([`297b2a4`](https://github.com/friskipradana/y-panel/commit/297b2a4))

### Perbaikan
- **desktop:** The wallpaper loader no longer covers the desktop ([`46e5c8c`](https://github.com/friskipradana/y-panel/commit/46e5c8c))

### Peningkatan
- **settings:** Tidy the Payments tab ([`bac880d`](https://github.com/friskipradana/y-panel/commit/bac880d))
- **settings:** The bank notification reader lives under Payments ([`c2e42b5`](https://github.com/friskipradana/y-panel/commit/c2e42b5))
- **settings:** A denser Settings window, and one Notifications tab ([`a6519ff`](https://github.com/friskipradana/y-panel/commit/a6519ff))
- **speedtest:** The Speed Test window uses the shared buttons and badges ([`1d14c73`](https://github.com/friskipradana/y-panel/commit/1d14c73))
- **taskbar:** The notification bell is its own component, flatter and denser ([`afd9e3a`](https://github.com/friskipradana/y-panel/commit/afd9e3a))

### Dokumentasi
- **hosting:** Step list for testing the purchase flow on a real server ([`2775d14`](https://github.com/friskipradana/y-panel/commit/2775d14))
- **notifications:** Realtime delivery through the queue, race conditions, thresholds for attacks ([`5d671bd`](https://github.com/friskipradana/y-panel/commit/5d671bd))
- **notifications:** Security notices for every account, and the order process in steps ([`c5555be`](https://github.com/friskipradana/y-panel/commit/c5555be))
- **notifications:** Design of the Telegram, WhatsApp Cloud and WAHA channels ([`1882840`](https://github.com/friskipradana/y-panel/commit/1882840))
- **notify:** What stage 1 built and where it differs, the Telegram test steps ([`96caa6a`](https://github.com/friskipradana/y-panel/commit/96caa6a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.29.0...v1.30.0

## [1.29.0] - 2026-10-18

View menu for the icons, free placement, reset, and a tidier phone bar.

### Fitur baru
- **desktop,mobile:** View menu for the icons, free placement, reset, and a tidier phone bar ([`0038e95`](https://github.com/friskipradana/y-panel/commit/0038e95))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.28.1...v1.29.0

## [1.28.1] - 2026-10-18

Origin editor is tall enough, host and origin lists are chips, the tip is one line.

### Perbaikan
- **settings:** Origin editor is tall enough, host and origin lists are chips, the tip is one line ([`3aec26c`](https://github.com/friskipradana/y-panel/commit/3aec26c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.28.0...v1.28.1

## [1.28.0] - 2026-10-18

Ringkasan, riwayat, dan revisi didorong lewat socket langsung, dan kamus bahasa Indonesia diterjemahkan.

### Fitur baru
- **agent,ui:** Ringkasan, riwayat, dan revisi didorong lewat socket langsung, dan kamus bahasa Indonesia diterjemahkan ([`5e464d1`](https://github.com/friskipradana/y-panel/commit/5e464d1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.27.0...v1.28.0

## [1.27.0] - 2026-10-18

5 perubahan, utamanya menu berkelompok, judul per halaman, dan isi tab di atas kit bersama.

### Fitur baru
- **settings:** Menu berkelompok, judul per halaman, dan isi tab di atas kit bersama ([`86e11a2`](https://github.com/friskipradana/y-panel/commit/86e11a2))
- **ui:** Tata letak ponsel di semua jendela, bar simpan Pengaturan, dan halaman Pengaturan yang lebih rapi ([`52a7cd0`](https://github.com/friskipradana/y-panel/commit/52a7cd0))
- **ui:** Tata letak ponsel diselesaikan dan beberapa jendela dirapikan ([`118ec91`](https://github.com/friskipradana/y-panel/commit/118ec91))
- **ui:** Meter pemakaian berubah menjadi peringatan di 75% dan bahaya di 90% ([`cda67b4`](https://github.com/friskipradana/y-panel/commit/cda67b4))

### Perbaikan
- **ui:** Peran dan status pengguna berbagi satu baris di ponsel ([`1f31ac1`](https://github.com/friskipradana/y-panel/commit/1f31ac1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.26.0...v1.27.0

## [1.26.0] - 2026-10-17

2 perubahan, utamanya kolom ala spreadsheet dan tampilan bersama di semua jendela.

### Fitur baru
- **ui:** Kolom ala spreadsheet dan tampilan bersama di semua jendela ([`d9090be`](https://github.com/friskipradana/y-panel/commit/d9090be))
- **agent:** Kueri tabel di agent, proyek yang diawasi, satu pemilik per port, dan penanganan berkas yang lebih aman ([`1e02257`](https://github.com/friskipradana/y-panel/commit/1e02257))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.25.0...v1.26.0

## [1.25.0] - 2026-10-17

3 perubahan, utamanya tabel yang sama di setiap tab, tab Volume, log langsung lewat WebSocket, dan domain lewat tunnel Cloudflare.

### Fitur baru
- **docker:** Tabel yang sama di setiap tab, tab Volume, log langsung lewat WebSocket, dan domain lewat tunnel Cloudflare ([`9dfe5c6`](https://github.com/friskipradana/y-panel/commit/9dfe5c6))
- **terminal:** Terminal minimal yang mengikuti tema aplikasi, satu menu aksi, pengelola pintasan sebagai panel terbelah, dan zoom ([`c820a28`](https://github.com/friskipradana/y-panel/commit/c820a28))

### Pemeliharaan
- **ui-rules:** Aturan desain dan check:ui diperketat ([`4f862e5`](https://github.com/friskipradana/y-panel/commit/4f862e5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.24.0...v1.25.0

## [1.24.0] - 2026-10-17

Akun dari admin wajib memilih kata sandi sendiri, dialog kirim akses, dan superadmin bisa membuat alamat panel saat membuat akun.

### Fitur baru
- **users:** Akun dari admin wajib memilih kata sandi sendiri, dialog kirim akses, dan superadmin bisa membuat alamat panel saat membuat akun ([`cd9c6cf`](https://github.com/friskipradana/y-panel/commit/cd9c6cf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.23.0...v1.24.0

## [1.23.0] - 2026-10-17

Subdomain yang dijual menjadi alamat panel pembeli (diarahkan ke panel, login terkunci untuk pemilik) dan templat pesan pemesanan untuk tombol order.

### Fitur baru
- **hosting:** Subdomain yang dijual menjadi alamat panel pembeli (diarahkan ke panel, login terkunci untuk pemilik) dan templat pesan pemesanan untuk tombol order ([`5b7e23c`](https://github.com/friskipradana/y-panel/commit/5b7e23c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.22.1...v1.23.0

## [1.22.1] - 2026-10-17

Home diberikan ke akunnya sebelum ditutup untuk yang lain, sehingga home milik root tidak lagi mengunci shell dari .bashrc.

### Perbaikan
- **osuser:** Home diberikan ke akunnya sebelum ditutup untuk yang lain, sehingga home milik root tidak lagi mengunci shell dari .bashrc ([`b3f2166`](https://github.com/friskipradana/y-panel/commit/b3f2166))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.22.0...v1.22.1

## [1.22.0] - 2026-10-17

2 perubahan, utamanya klien Ookla dipasang secara privat dari arsip resmi.

### Fitur baru
- **speedtest:** Klien Ookla dipasang secara privat dari arsip resmi ([`3f1d298`](https://github.com/friskipradana/y-panel/commit/3f1d298))

### Perbaikan
- **terminal:** Lingkungan shell yang bersih, kepemilikan sesi, validasi target ssh dan cwd, batas sesi, mematikan process group, dan home 0700 ([`3f1d298`](https://github.com/friskipradana/y-panel/commit/3f1d298))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.21.0...v1.22.0

## [1.21.0] - 2026-10-17

2 perubahan, utamanya tab Hosting bersekat dengan daftar kesiapan, pemilih domain berupa dropdown, dan paket contoh saat pertama kali dinyalakan.

### Fitur baru
- **hosting:** Tab Hosting bersekat dengan daftar kesiapan, pemilih domain berupa dropdown, dan paket contoh saat pertama kali dinyalakan ([`433cb63`](https://github.com/friskipradana/y-panel/commit/433cb63))

### Perbaikan
- **speedtest:** Busur tidak lagi tertinggal dari penanda, tab di dalam kartu, dan tabel riwayat dirapikan dengan tombol hapus ([`433cb63`](https://github.com/friskipradana/y-panel/commit/433cb63))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.20.0...v1.21.0

## [1.20.0] - 2026-10-17

Google (M-Lab NDT7) dan Speedtest.net/CBN (klien Ookla, lisensi disetujui superadmin) sebagai server uji kecepatan.

### Fitur baru
- **speedtest:** Google (M-Lab NDT7) dan Speedtest.net/CBN (klien Ookla, lisensi disetujui superadmin) sebagai server uji kecepatan ([`7c78aa6`](https://github.com/friskipradana/y-panel/commit/7c78aa6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.19.0...v1.20.0

## [1.19.0] - 2026-10-17

Pencarian cepat dibangun ulang (daftar sadar peran dari data, lompat ke tab pengaturan, jendela terbuka, terakhir dipakai, peringkat ketat dengan kata kunci Indonesia/Inggris, i18n) dan ikon desktop Speed Test.

### Fitur baru
- **search:** Pencarian cepat dibangun ulang (daftar sadar peran dari data, lompat ke tab pengaturan, jendela terbuka, terakhir dipakai, peringkat ketat dengan kata kunci Indonesia/Inggris, i18n) dan ikon desktop Speed Test ([`1ae6e97`](https://github.com/friskipradana/y-panel/commit/1ae6e97))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.18.0...v1.19.0

## [1.18.0] - 2026-10-17

4 perubahan, utamanya paket layanan: database, API, pengelola paket, harga di halaman depan, serta paket per akun dengan masa berlaku dan masa tenggang.

### Fitur baru
- **hosting:** Paket layanan: database, API, pengelola paket, harga di halaman depan, serta paket per akun dengan masa berlaku dan masa tenggang ([`4f8114d`](https://github.com/friskipradana/y-panel/commit/4f8114d))
- **hosting:** Subdomain yang bisa dijual: domain Cloudflare yang ditawarkan, panel subdomain pembeli, tunnel pembawa, sinkron DNS, tangguhkan bersama akun, dan kuota paket ([`80b1abb`](https://github.com/friskipradana/y-panel/commit/80b1abb))
- **hosting:** Tab Pengaturan Hosting (saklar mode hosting, akun demo dipindah ke sana), Umum mendapat saklar landing page dan pengindeksan, dan halaman publik serta aturan crawler mengikutinya ([`4ce0a17`](https://github.com/friskipradana/y-panel/commit/4ce0a17))
- **users:** Pengelolaan akun untuk hosting: tab dan filter status paket dengan hitungan, paket dan subdomain per akun, buat akun dengan paket, perpanjang sekali klik, dan subdomain mengikuti tangguhkan/hapus ([`0a50dec`](https://github.com/friskipradana/y-panel/commit/0a50dec))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.17.1...v1.18.0

## [1.17.1] - 2026-10-16

Unduhan mencoba host berikutnya bila satu tidak mengukur apa pun, mengulang koneksi yang terputus, batas waktu dial/handshake yang nyata, dukungan proxy, dan penjelasan batas laju HTTP 429.

### Perbaikan
- **speedtest:** Unduhan mencoba host berikutnya bila satu tidak mengukur apa pun, mengulang koneksi yang terputus, batas waktu dial/handshake yang nyata, dukungan proxy, dan penjelasan batas laju HTTP 429 ([`d4d1eb1`](https://github.com/friskipradana/y-panel/commit/d4d1eb1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.17.0...v1.17.1

## [1.17.0] - 2026-10-16

Memilih server pengukuran, User-Agent gaya browser untuk host kecepatan, meter dirancang ulang dengan tanda dan penanda, serta ubin unduh dan unggah besar dengan perbandingan terhadap uji sebelumnya.

### Fitur baru
- **speedtest:** Memilih server pengukuran, User-Agent gaya browser untuk host kecepatan, meter dirancang ulang dengan tanda dan penanda, serta ubin unduh dan unggah besar dengan perbandingan terhadap uji sebelumnya ([`eda9711`](https://github.com/friskipradana/y-panel/commit/eda9711))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.16.1...v1.17.0

## [1.16.1] - 2026-10-16

Uji server memeriksa status HTTP, beralih ke host unduhan lain, dan melaporkan alasan sebuah angka tidak ada.

### Perbaikan
- **speedtest:** Uji server memeriksa status HTTP, beralih ke host unduhan lain, dan melaporkan alasan sebuah angka tidak ada ([`cb7eeb4`](https://github.com/friskipradana/y-panel/commit/cb7eeb4))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.16.0...v1.16.1

## [1.16.0] - 2026-10-16

Meter langsung, langkah, dan jejak per angka; uji server mengalirkan NDJSON sehingga nilai terisi waktu nyata.

### Fitur baru
- **speedtest:** Meter langsung, langkah, dan jejak per angka; uji server mengalirkan NDJSON sehingga nilai terisi waktu nyata ([`3302ecb`](https://github.com/friskipradana/y-panel/commit/3302ecb))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.15.0...v1.16.0

## [1.15.0] - 2026-10-16

Jendela Speed Test (perangkat ke panel dari browser, panel ke internet oleh agent), pengalih bahasa di bar atas ponsel dan halaman depan, dan konfirmasi hapus widget di beranda ponsel muncul.

### Fitur baru
- **speedtest:** Jendela Speed Test (perangkat ke panel dari browser, panel ke internet oleh agent), pengalih bahasa di bar atas ponsel dan halaman depan, dan konfirmasi hapus widget di beranda ponsel muncul ([`3db64d9`](https://github.com/friskipradana/y-panel/commit/3db64d9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.14.3...v1.15.0

## [1.14.3] - 2026-10-16

Non-superadmin melihat keamanan miliknya (pemakaian dan kata sandi), bukan formulir reset host; kueri pembayaran dan notifikasi hanya berjalan untuk peran yang diizinkan; tidak pernah berada di tab tersembunyi.

### Perbaikan
- **settings:** Non-superadmin melihat keamanan miliknya (pemakaian dan kata sandi), bukan formulir reset host; kueri pembayaran dan notifikasi hanya berjalan untuk peran yang diizinkan; tidak pernah berada di tab tersembunyi ([`9a7d2c9`](https://github.com/friskipradana/y-panel/commit/9a7d2c9))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.14.2...v1.14.3

## [1.14.2] - 2026-10-16

Tombol demo selembut tombol pemasang, dengan tepi dan label biru.

### Peningkatan
- **landing:** Tombol demo selembut tombol pemasang, dengan tepi dan label biru ([`1f87de3`](https://github.com/friskipradana/y-panel/commit/1f87de3))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.14.1...v1.14.2

## [1.14.1] - 2026-10-16

Tombol demo berkontur dengan biru login.

### Peningkatan
- **landing:** Tombol demo berkontur dengan biru login ([`5c97e67`](https://github.com/friskipradana/y-panel/commit/5c97e67))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.14.0...v1.14.1

## [1.14.0] - 2026-10-16

Komponen Checkbox, ukuran dan lebar penuh Button, dan Badge interaktif; badge, kotak centang, dan textarea mentah dimigrasikan ke kit; check:ui menandai kotak centang mentah.

### Fitur baru
- **ui-kit:** Komponen Checkbox, ukuran dan lebar penuh Button, dan Badge interaktif; badge, kotak centang, dan textarea mentah dimigrasikan ke kit; check:ui menandai kotak centang mentah ([`472c4b2`](https://github.com/friskipradana/y-panel/commit/472c4b2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.13.1...v1.14.0

## [1.13.1] - 2026-10-16

2 perubahan, utamanya hanya superadmin yang mengambil riwayat metrik host (akun lain mendapat 403 tiap 5 detik).

### Perbaikan
- **widgets:** Hanya superadmin yang mengambil riwayat metrik host (akun lain mendapat 403 tiap 5 detik) ([`2cee2cc`](https://github.com/friskipradana/y-panel/commit/2cee2cc))

### Peningkatan
- **ui-kit:** Kolom lebih tenang dengan hover dan satu status fokus, tombol default menjadi tombol sekunder sungguhan, dan panel dropdown lebih bersih ([`6ecd653`](https://github.com/friskipradana/y-panel/commit/6ecd653))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.13.0...v1.13.1

## [1.13.0] - 2026-10-16

Jendela database dan Cloudflare hanya-baca untuk akun demo, dan urutan bar atas ponsel: cari, notifikasi, tema, profil.

### Fitur baru
- **demo:** Jendela database dan Cloudflare hanya-baca untuk akun demo, dan urutan bar atas ponsel: cari, notifikasi, tema, profil ([`fcbcb53`](https://github.com/friskipradana/y-panel/commit/fcbcb53))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.12.2...v1.13.0

## [1.12.2] - 2026-10-16

Tombol hero dibedakan, taskbar desktop lebih ringan, pengalih tema di bar atas ponsel, dan menu profil mengikuti matriks akses.

### Peningkatan
- Tombol hero dibedakan, taskbar desktop lebih ringan, pengalih tema di bar atas ponsel, dan menu profil mengikuti matriks akses ([`7327de5`](https://github.com/friskipradana/y-panel/commit/7327de5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.12.1...v1.12.2

## [1.12.1] - 2026-10-16

2 perubahan, utamanya kartu kredensial demo dihapus; tombol di hero tetap ada.

### Pemeliharaan
- **landing:** Kartu kredensial demo dihapus; tombol di hero tetap ada ([`793d494`](https://github.com/friskipradana/y-panel/commit/793d494))
- **login:** Kembali ke desain halaman login sebelumnya (pil kaca di atas wallpaper) ([`594aab3`](https://github.com/friskipradana/y-panel/commit/594aab3))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.12.0...v1.12.1

## [1.12.0] - 2026-10-16

Satu aksi login di hero, panduan pemasangan di halaman sendiri, bagian filosofi, kartu artikel dengan sampul, transisi halaman bertema, dan kartu login bersih.

### Fitur baru
- **public:** Satu aksi login di hero, panduan pemasangan di halaman sendiri, bagian filosofi, kartu artikel dengan sampul, transisi halaman bertema, dan kartu login bersih ([`6e7871b`](https://github.com/friskipradana/y-panel/commit/6e7871b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.11.1...v1.12.0

## [1.11.1] - 2026-10-16

Menu aplikasi, dock, dan pengecekan pembaruan mengikuti matriks akses akun, bukan penanda admin-saja yang lama.

### Perbaikan
- **ui:** Menu aplikasi, dock, dan pengecekan pembaruan mengikuti matriks akses akun, bukan penanda admin-saja yang lama ([`a2cc655`](https://github.com/friskipradana/y-panel/commit/a2cc655))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.11.0...v1.11.1

## [1.11.0] - 2026-10-16

Isi widget menyesuaikan lebar kartu (faktor zoom, langsung saat diubah ukurannya).

### Fitur baru
- **widgets:** Isi widget menyesuaikan lebar kartu (faktor zoom, langsung saat diubah ukurannya) ([`40a58b0`](https://github.com/friskipradana/y-panel/commit/40a58b0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.10.0...v1.11.0

## [1.10.0] - 2026-10-16

3 perubahan, utamanya gagang ubah ukuran seperti jendela, penempatan lepas yang dapat diprediksi, dan daftar catatan tetap di konfigurasi.

### Fitur baru
- **widgets:** Gagang ubah ukuran seperti jendela, penempatan lepas yang dapat diprediksi, dan daftar catatan tetap di konfigurasi ([`a553cb2`](https://github.com/friskipradana/y-panel/commit/a553cb2))

### Perbaikan
- **tooling:** Skrip pembersih atribusi memakai nama ref lengkap saat membuat cabang lokal, dan klon sementara dibersihkan di setiap keluar ([`bc43f9e`](https://github.com/friskipradana/y-panel/commit/bc43f9e))

### Pemeliharaan
- **tooling:** Skrip untuk membersihkan atribusi AI dari riwayat, force-push, dan menyegarkan kontributor GitHub ([`cf905c1`](https://github.com/friskipradana/y-panel/commit/cf905c1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.9.0...v1.10.0

## [1.9.0] - 2026-10-16

7 perubahan, utamanya akun bergaya hosting: hierarki induk, tampilan sumber daya per akun, kemampuan peran pengguna, serta pengaturan host dan info sistem hanya untuk superadmin.

### Fitur baru
- **isolation:** Akun bergaya hosting: hierarki induk, tampilan sumber daya per akun, kemampuan peran pengguna, serta pengaturan host dan info sistem hanya untuk superadmin ([`560e27e`](https://github.com/friskipradana/y-panel/commit/560e27e))
- **isolation:** Slice cgroup untuk shell akun, endpoint eksekusi terminal, alat MCP per akun, dan memindahkan akun antar admin ([`2556b5f`](https://github.com/friskipradana/y-panel/commit/2556b5f))
- **isolation:** Matriks jendela dan pengaturan per peran, tampilan sumber daya akun, widget per peran, dan dokumentasi ([`17c3518`](https://github.com/friskipradana/y-panel/commit/17c3518))
- Ping untuk setiap akun dengan kebijakan alamat publik, serta kunci HMAC buram pada URL publik database dan jalur Adminer ([`2a12dab`](https://github.com/friskipradana/y-panel/commit/2a12dab))

### Perbaikan
- **public:** 404 untuk alamat tak dikenal tanpa sesi, manifes dan ikon publik, IP klien tepercaya untuk pembatas laju, pembatas login per akun, dan halaman MCP lebih tenang ([`3a35fb1`](https://github.com/friskipradana/y-panel/commit/3a35fb1))
- **widgets:** Ukuran jendela tidak lagi menarik posisi tersimpan ke atas, tumpang tindih hanya turun, dan penempelan vertikal lebih rapat; widget catatan menyimpan daftar catatan ([`2aa7e38`](https://github.com/friskipradana/y-panel/commit/2aa7e38))

### Peningkatan
- **alerts:** Kartu solid, tombol batal berkontur, tombol bahaya tanpa cahaya, baris kosong menjadi paragraf, dan varian tombol outline ([`2262687`](https://github.com/friskipradana/y-panel/commit/2262687))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.8.0...v1.9.0

## [1.8.0] - 2026-10-16

2 perubahan, utamanya akun demo publik bisa dinyalakan atau dimatikan dari Pengaturan > Umum (superadmin), dengan env sebagai bawaan.

### Fitur baru
- **demo:** Akun demo publik bisa dinyalakan atau dimatikan dari Pengaturan > Umum (superadmin), dengan env sebagai bawaan ([`8baacc0`](https://github.com/friskipradana/y-panel/commit/8baacc0))

### Peningkatan
- **alerts:** Dialog konfirmasi dan peringatan memakai kit UI: lencana ikon, teks rata kiri, tombol rata kanan, dan konfirmasi merah untuk aksi berisiko ([`1940e6b`](https://github.com/friskipradana/y-panel/commit/1940e6b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.7.2...v1.8.0

## [1.7.2] - 2026-10-15

Daftar alat, jumlah, dan catatan dibuat ulang dari registri yang berjalan.

### Dokumentasi
- **mcp:** Daftar alat, jumlah, dan catatan dibuat ulang dari registri yang berjalan ([`e45e4e7`](https://github.com/friskipradana/y-panel/commit/e45e4e7))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.7.1...v1.7.2

## [1.7.1] - 2026-10-15

2 perubahan, utamanya referrer asal-sama agar POST login Adminer mempertahankan Origin, dan halaman status 403/404/500 lebih sederhana dan bertema.

### Perbaikan
- **adminer,status:** Referrer asal-sama agar POST login Adminer mempertahankan Origin, dan halaman status 403/404/500 lebih sederhana dan bertema ([`42722e3`](https://github.com/friskipradana/y-panel/commit/42722e3))
- **mobile:** Tab bar alat Docker muat, aksi baris entitas di baris sendiri yang rata, dan penghitung pencarian proyek di bawah kolom ([`47004d0`](https://github.com/friskipradana/y-panel/commit/47004d0))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.7.0...v1.7.1

## [1.7.0] - 2026-10-15

13 perubahan, utamanya aliran WebSocket langsung untuk widget jaringan, CPU, dan ping (sampel per detik, probe ping dari server).

### Fitur baru
- **widgets:** Aliran WebSocket langsung untuk widget jaringan, CPU, dan ping (sampel per detik, probe ping dari server) ([`8246be7`](https://github.com/friskipradana/y-panel/commit/8246be7))
- **mcp:** Alat untuk database pengguna, preset terminal, pemakaian sendiri, status dan penerapan pembaruan, serta dokumen resmi; katalog dibuat ulang ([`33d1e8a`](https://github.com/friskipradana/y-panel/commit/33d1e8a))
- **docs:** Toolbar editor artikel dengan unggah gambar, gambar markdown, dan tangkapan layar di artikel resmi ([`cfe6d58`](https://github.com/friskipradana/y-panel/commit/cfe6d58))
- **public:** Halaman depan, artikel, dan panduan MCP mengikuti mode terang/gelap dengan tombol di header ([`ec14aca`](https://github.com/friskipradana/y-panel/commit/ec14aca))
- **update,alerts:** Dialog log pembaruan langsung yang tidak bisa ditutup, pengecekan pembaruan lebih cepat, dan dialog peringatan yang aksesibel dan aman ([`b6c4a3e`](https://github.com/friskipradana/y-panel/commit/b6c4a3e))
- **db,mobile,landing:** Masuk Adminer dari jendela Database, penelusuran tabel kosong diperbaiki, ponsel mempertahankan aplikasi dan kembali ke beranda saat ditutup, tombol demo mengisi login ([`9a70e2c`](https://github.com/friskipradana/y-panel/commit/9a70e2c))

### Perbaikan
- **ui:** Dialog muat di layar ponsel, formulir deploy satu kolom, dan versi database spesifik menggantikan tag alpine ([`ce440ec`](https://github.com/friskipradana/y-panel/commit/ce440ec))
- **ui:** Jendela Docker, terminal, Cloudflare, proyek, pengelola file, dan pengguna di ponsel, serta bar tombol terminal ([`3af3647`](https://github.com/friskipradana/y-panel/commit/3af3647))
- **terminal:** Pintasan salin/tempel, dan pintasan global tidak lagi mengambil Esc, Ctrl+K, dan tombol Alt di dalam terminal dan editor ([`f1d9792`](https://github.com/friskipradana/y-panel/commit/f1d9792))
- **widgets:** Kunci widget bertahan setelah muat ulang sebelum sinkron, dan widget terkunci tidak bergeser saat tata letak dirapikan ([`11fc4fa`](https://github.com/friskipradana/y-panel/commit/11fc4fa))

### Dokumentasi
- Daftar komponen untuk toolbar editor artikel dan gambar ([`b5a1738`](https://github.com/friskipradana/y-panel/commit/b5a1738))

### Pemeliharaan
- **rename:** Perubahan nama ypanel/ui-panel menjadi reneo diselesaikan pada cookie, penanda env, berkas DNS, preset, kunci penyimpanan, skrip deploy, dan dokumentasi ([`d3007f1`](https://github.com/friskipradana/y-panel/commit/d3007f1))
- **license:** Lisensi menyebut kontributor Reneo sebagai pemegang hak cipta dan daftar kontributor mengikuti GitHub ([`6bfb263`](https://github.com/friskipradana/y-panel/commit/6bfb263))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.6.0...v1.7.0

## [1.6.0] - 2026-10-15

3 perubahan, utamanya jendela Widget dibangun ulang dengan daftar terpasang dan hapus, tombol hapus di beranda ponsel, dan aturan desktop plus mobile.

### Fitur baru
- **widgets:** Jendela Widget dibangun ulang dengan daftar terpasang dan hapus, tombol hapus di beranda ponsel, dan aturan desktop plus mobile ([`9a63ada`](https://github.com/friskipradana/y-panel/commit/9a63ada))
- **databases:** Pilihan versi, lencana di jendela Docker, dan pengelola halaman penuh di /database/{id} ([`43cd798`](https://github.com/friskipradana/y-panel/commit/43cd798))
- **mobile:** Splash boot bermerek dan halaman login yang ramah ponsel ([`85ede79`](https://github.com/friskipradana/y-panel/commit/85ede79))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.5.1...v1.6.0

## [1.5.1] - 2026-10-15

2 perubahan, utamanya perubahan Umum dan Host divalidasi dan diterapkan dengan aman, pesan galat lebih jelas, dan status pembaruan.

### Perbaikan
- **settings:** Perubahan Umum dan Host divalidasi dan diterapkan dengan aman, pesan galat lebih jelas, dan status pembaruan ([`02df13b`](https://github.com/friskipradana/y-panel/commit/02df13b))

### Dokumentasi
- README memakai tangkapan layar halaman depan ([`964cc9f`](https://github.com/friskipradana/y-panel/commit/964cc9f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.5.0...v1.5.1

## [1.5.0] - 2026-10-15

2 perubahan, utamanya kelola tabel, konsol SQL, pengguna dan izin, serta kata sandi dari jendela Database.

### Fitur baru
- **databases:** Kelola tabel, konsol SQL, pengguna dan izin, serta kata sandi dari jendela Database ([`45486aa`](https://github.com/friskipradana/y-panel/commit/45486aa))
- SEO dan penemuan oleh AI, dokumen resmi tersinkron, antarmuka administrasi database, dan README disegarkan ([`bb46f13`](https://github.com/friskipradana/y-panel/commit/bb46f13))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.4.0...v1.5.0

## [1.4.0] - 2026-10-15

Changelog dari GitHub, artikel publik dengan editor dokumen markdown, info sistem dan log dirombak, serta widget vital sistem tidak ada di ponsel.

### Fitur baru
- Changelog dari GitHub, artikel publik dengan editor dokumen markdown, info sistem dan log dirombak, serta widget vital sistem tidak ada di ponsel ([`34adc26`](https://github.com/friskipradana/y-panel/commit/34adc26))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.3.0...v1.4.0

## [1.3.0] - 2026-10-15

2 perubahan, utamanya database kelolaan pengguna di jendela Database, tab database Reneo dipindah ke Pengaturan khusus superadmin, dan runtime proyek diperkuat.

### Fitur baru
- **databases:** Database kelolaan pengguna di jendela Database, tab database Reneo dipindah ke Pengaturan khusus superadmin, dan runtime proyek diperkuat ([`7dd70d4`](https://github.com/friskipradana/y-panel/commit/7dd70d4))

### Pemeliharaan
- **ui:** Ikon Sparkles dari lucide dilarang di mana pun dan ditegakkan oleh check:ui ([`9ae5376`](https://github.com/friskipradana/y-panel/commit/9ae5376))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.2.0...v1.3.0

## [1.2.0] - 2026-10-15

4 perubahan, utamanya hierarki peran, perubahan kuota yang aman, pemakaian, reset dan ganti kata sandi, serta penangguhan atau penghapusan akun menghentikan beban kerjanya.

### Fitur baru
- **accounts:** Hierarki peran, perubahan kuota yang aman, pemakaian, reset dan ganti kata sandi, serta penangguhan atau penghapusan akun menghentikan beban kerjanya ([`90d2c11`](https://github.com/friskipradana/y-panel/commit/90d2c11))
- **demo:** Akun demo hanya-baca dengan kartu di halaman depan, serta penyempurnaan jendela proyek, database, sistem, dan log ([`9ddbc6e`](https://github.com/friskipradana/y-panel/commit/9ddbc6e))
- **demo,landing:** Daftar izin demo diperketat, proyek contoh disiapkan, halaman depan ponsel dirapikan, dan jendela pengguna dipecah ([`d5d435c`](https://github.com/friskipradana/y-panel/commit/d5d435c))
- **mobile:** Urutan dan kunci widget per ponsel, layar kunci di menu akun, serta galeri widget dan judul jendela diterjemahkan ([`bdd5be5`](https://github.com/friskipradana/y-panel/commit/bdd5be5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.1.2...v1.2.0

## [1.1.2] - 2026-10-15

Pilihan tata letak lewat ?ui= hanya berlaku satu kali muat halaman, dan muat ulang tanpanya kembali ke otomatis.

### Perbaikan
- **mobile:** Pilihan tata letak lewat ?ui= hanya berlaku satu kali muat halaman, dan muat ulang tanpanya kembali ke otomatis ([`1ec334d`](https://github.com/friskipradana/y-panel/commit/1ec334d))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.1.1...v1.1.2

## [1.1.1] - 2026-10-15

Berkas tsconfig.app.tsbuildinfo tidak lagi dilacak git.

### Pemeliharaan
- Berkas tsconfig.app.tsbuildinfo tidak lagi dilacak git ([`f768f5a`](https://github.com/friskipradana/y-panel/commit/f768f5a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.1.0...v1.1.1

## [1.1.0] - 2026-10-15

6 perubahan, utamanya tata letak ponsel untuk beranda dan aplikasi panel.

### Fitur baru
- **mobile:** Tata letak ponsel untuk beranda dan aplikasi panel ([`15e77ec`](https://github.com/friskipradana/y-panel/commit/15e77ec))
- **mobile:** Lonceng notifikasi, pengalih tema di menu akun, dan editor file mengelola gulirnya sendiri ([`6993cab`](https://github.com/friskipradana/y-panel/commit/6993cab))
- **mobile:** Membuka jendela apa pun dari palet, profil dan aplikasi tambahan di ponsel, bar alat log dan tab pengaturan muat di layar ([`376f38c`](https://github.com/friskipradana/y-panel/commit/376f38c))

### Perbaikan
- **mobile:** Aksi baris entitas terbungkus, dan kolom pengelola file dilepas di jendela sempit ([`f53422c`](https://github.com/friskipradana/y-panel/commit/f53422c))
- **widgets:** Tata letak widget tersimpan tidak pernah dipaksa saat tampilan ponsel aktif ([`9118c8c`](https://github.com/friskipradana/y-panel/commit/9118c8c))

### Peningkatan
- **mobile:** Gaya khusus ponsel dibatasi pada shell ponsel, sehingga jendela desktop tidak berubah ([`70d624c`](https://github.com/friskipradana/y-panel/commit/70d624c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.0.3...v1.1.0

## [1.0.3] - 2026-10-15

/docs/mcp tetap bisa dibuka tanpa sesi, dan panduan MCP memakai daftar, bukan kartu.

### Perbaikan
- **public:** /docs/mcp tetap bisa dibuka tanpa sesi, dan panduan MCP memakai daftar, bukan kartu ([`4ce9895`](https://github.com/friskipradana/y-panel/commit/4ce9895))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.0.2...v1.0.3

## [1.0.2] - 2026-10-15

Hiasan tanpa fungsi dibuang, daftar dan tabel menggantikan kisi kartu.

### Perbaikan
- **landing:** Hiasan tanpa fungsi dibuang, daftar dan tabel menggantikan kisi kartu ([`c99bf26`](https://github.com/friskipradana/y-panel/commit/c99bf26))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.0.1...v1.0.2

## [1.0.1] - 2026-10-15

Tata letak responsif untuk ponsel dan tablet.

### Perbaikan
- **landing:** Tata letak responsif untuk ponsel dan tablet ([`3048c5e`](https://github.com/friskipradana/y-panel/commit/3048c5e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v1.0.0...v1.0.1

## [1.0.0] - 2026-10-15

8 perubahan, utamanya nama YPanel menjadi Reneo di antarmuka, installer, runtime, dan dokumentasi, dengan halaman depan, filosofi, dan set ikon baru.

### Fitur baru
- **brand:** Nama YPanel menjadi Reneo di antarmuka, installer, runtime, dan dokumentasi, dengan halaman depan, filosofi, dan set ikon baru ([`aaf79a1`](https://github.com/friskipradana/y-panel/commit/aaf79a1))
- **runtime:** Penamaan Reneo dengan alias variabel RENEO_* dan cadangan ke nama ypanel lama ([`580593b`](https://github.com/friskipradana/y-panel/commit/580593b))
- **updater:** Memeriksa dan memasang rilis lewat CLI dan antarmuka web ([`7a142ff`](https://github.com/friskipradana/y-panel/commit/7a142ff))
- **installer:** Pemasangan satu baris curl | sudo bash, berkas .run aman untuk pipa, dan aset sha256 ([`4f27b95`](https://github.com/friskipradana/y-panel/commit/4f27b95))
- **landing:** Panduan pemasangan langkah demi langkah ([`2e5bd16`](https://github.com/friskipradana/y-panel/commit/2e5bd16))
- **landing:** Halaman depan Reneo, filosofi, dan set ikon dari kit merek REN ([`b30c9b4`](https://github.com/friskipradana/y-panel/commit/b30c9b4))

### Perbaikan
- **landing:** Perintah pemasangan di hero dirapikan dan pratinjau Cloudflare memakai reneo.my.id ([`02725f1`](https://github.com/friskipradana/y-panel/commit/02725f1))

### Dokumentasi
- Dokumentasi filosofi dan prinsip Reneo ([`fa4d3f2`](https://github.com/friskipradana/y-panel/commit/fa4d3f2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.25.0...v1.0.0

## [0.25.0] - 2026-10-13

Katalog alat langsung dari agent, sehingga panduan selalu sama dengan agent.

### Fitur baru
- **mcp:** Katalog alat langsung dari agent, sehingga panduan selalu sama dengan agent ([`588d165`](https://github.com/friskipradana/y-panel/commit/588d165))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.24.0...v0.25.0

## [0.24.0] - 2026-10-13

Alat operasi host untuk disk, firewall, dan membuka PostgreSQL ke luar.

### Fitur baru
- **mcp:** Alat operasi host untuk disk, firewall, dan membuka PostgreSQL ke luar ([`ecbdbdf`](https://github.com/friskipradana/y-panel/commit/ecbdbdf))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.23.3...v0.24.0

## [0.23.3] - 2026-10-13

Palet perintah dan pratinjau penempelan tetap berada di atas jendela.

### Perbaikan
- **desktop:** Palet perintah dan pratinjau penempelan tetap berada di atas jendela ([`0649b9e`](https://github.com/friskipradana/y-panel/commit/0649b9e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.23.2...v0.23.3

## [0.23.2] - 2026-10-13

Tata letak memakai tinggi terukur dan tumpang tindih diselesaikan ke tempat kosong terdekat.

### Perbaikan
- **widgets:** Tata letak memakai tinggi terukur dan tumpang tindih diselesaikan ke tempat kosong terdekat ([`df9fb78`](https://github.com/friskipradana/y-panel/commit/df9fb78))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.23.1...v0.23.2

## [0.23.1] - 2026-10-13

Posisi widget yang dilepas dipertahankan, jendela menempel ke tepi, dan jendela bertingkat serta dibatasi dalam layar.

### Perbaikan
- **desktop:** Posisi widget yang dilepas dipertahankan, jendela menempel ke tepi, dan jendela bertingkat serta dibatasi dalam layar ([`6bb5b1b`](https://github.com/friskipradana/y-panel/commit/6bb5b1b))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.23.0...v0.23.1

## [0.23.0] - 2026-10-13

Halaman depan dan panduan MCP dibangun ulang, dan menampilkan versi panel yang sebenarnya.

### Fitur baru
- **public:** Halaman depan dan panduan MCP dibangun ulang, dan menampilkan versi panel yang sebenarnya ([`7c059c8`](https://github.com/friskipradana/y-panel/commit/7c059c8))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.22.0...v0.23.0

## [0.22.0] - 2026-10-13

API aturan pengalihan (redirect) dan alat MCP-nya.

### Fitur baru
- **cloudflare:** API aturan pengalihan (redirect) dan alat MCP-nya ([`0592987`](https://github.com/friskipradana/y-panel/commit/0592987))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.21.0...v0.22.0

## [0.21.0] - 2026-10-13

2 perubahan, utamanya katalog alat diperluas menjadi 97 alat, dengan anotasi, prompt, dan kontrol widget.

### Fitur baru
- **mcp:** Katalog alat diperluas menjadi 97 alat, dengan anotasi, prompt, dan kontrol widget ([`1d242e1`](https://github.com/friskipradana/y-panel/commit/1d242e1))

### Pemeliharaan
- **release:** Catatan CHANGELOG diterbitkan sebagai isi rilis GitHub ([`2ec8b71`](https://github.com/friskipradana/y-panel/commit/2ec8b71))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.20.0...v0.21.0

## [0.20.0] - 2026-10-13

2 perubahan, utamanya widget lalu lintas jaringan dan berkas bahasa Indonesia/Inggris.

### Fitur baru
- Widget lalu lintas jaringan dan berkas bahasa Indonesia/Inggris ([`2aea861`](https://github.com/friskipradana/y-panel/commit/2aea861))

### Perbaikan
- **installer:** Service dimulai setelah pemasangan, deteksi database diperbaiki, agent siap pakai disertakan, dan keluaran lebih jelas ([`aab9836`](https://github.com/friskipradana/y-panel/commit/aab9836))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.19.1...v0.20.0

## [0.19.1] - 2026-10-13

Lalu lintas jaringan hanya menghitung antarmuka fisik, dan migrasi widgets_data ditambahkan.

### Perbaikan
- **agent:** Lalu lintas jaringan hanya menghitung antarmuka fisik, dan migrasi widgets_data ditambahkan ([`bbbbf7f`](https://github.com/friskipradana/y-panel/commit/bbbbf7f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.19.0...v0.19.1

## [0.19.0] - 2026-10-13

5 perubahan, utamanya terminal tetap hidup dan bisa tersambung ulang, pengecekan ping, riwayat metrik, dan tata letak widget per pengguna.

### Fitur baru
- **agent:** Terminal tetap hidup dan bisa tersambung ulang, pengecekan ping, riwayat metrik, dan tata letak widget per pengguna ([`56d2369`](https://github.com/friskipradana/y-panel/commit/56d2369))
- **widgets:** Grafik garis yang tersimpan, monitor ping, banyak catatan tempel, dan kontrol jendela yang muncul saat kursor di atasnya ([`84e0cd9`](https://github.com/friskipradana/y-panel/commit/84e0cd9))

### Peningkatan
- **ui:** Kit UI bersama, jendela besar dipecah menjadi hook dan bagian, dan klien sambung ulang terminal ([`cb9606d`](https://github.com/friskipradana/y-panel/commit/cb9606d))

### Dokumentasi
- Aturan sistem desain, daftar komponen, aturan kit UI, dan pedoman anti-slop ([`29c28da`](https://github.com/friskipradana/y-panel/commit/29c28da))

### Pemeliharaan
- Validator check:ui dan pembuat catatan rilis yang dirombak ([`e2140ae`](https://github.com/friskipradana/y-panel/commit/e2140ae))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.18.1...v0.19.0

## [0.18.1] - 2026-10-12

Menambah alat cloudflare_create_tunnel_route dan hapus DNS, serta menimpa konflik DNS secara otomatis.

### Perbaikan
- **mcp:** Menambah alat cloudflare_create_tunnel_route dan hapus DNS, serta menimpa konflik DNS secara otomatis ([`2d39dd6`](https://github.com/friskipradana/y-panel/commit/2d39dd6))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.18.0...v0.18.1

## [0.18.0] - 2026-10-12

Integrasi server MCP dan antarmuka pengaturannya.

### Fitur baru
- Integrasi server MCP dan antarmuka pengaturannya ([`a90c51f`](https://github.com/friskipradana/y-panel/commit/a90c51f))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.17.0...v0.18.0

## [0.17.0] - 2026-10-12

Middleware HTTP, integrasi MCP, dukungan API Cloudflare, dan antarmuka token API.

### Fitur baru
- Middleware HTTP, integrasi MCP, dukungan API Cloudflare, dan antarmuka token API ([`8c36923`](https://github.com/friskipradana/y-panel/commit/8c36923))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.16.0...v0.17.0

## [0.16.0] - 2026-10-12

2 perubahan, utamanya middleware server, API alat MCP, dan penangan HTTP MCP.

### Fitur baru
- Middleware server, API alat MCP, dan penangan HTTP MCP ([`e438bbe`](https://github.com/friskipradana/y-panel/commit/e438bbe))
- Komponen ApiTokensTab di Pengaturan ([`d92c9b2`](https://github.com/friskipradana/y-panel/commit/d92c9b2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.15.0...v0.16.0

## [0.15.0] - 2026-10-12

Endpoint publik dan panduan pengguna MCP.

### Fitur baru
- **mcp:** Endpoint publik dan panduan pengguna MCP ([`e2e282c`](https://github.com/friskipradana/y-panel/commit/e2e282c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.14.1...v0.15.0

## [0.14.1] - 2026-10-12

Rilis pemeliharaan: hanya penomoran versi dan catatan rilis, tanpa perubahan fungsi.

### Pemeliharaan
- Rilis pemeliharaan: hanya penomoran versi dan catatan rilis, tanpa perubahan fungsi

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.14.0...v0.14.1

## [0.14.0] - 2026-10-12

Server MCP dan antarmuka pengaturan token API.

### Fitur baru
- Server MCP dan antarmuka pengaturan token API ([`8507547`](https://github.com/friskipradana/y-panel/commit/8507547))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.13.1...v0.14.0

## [0.13.1] - 2026-10-12

Rilis pemeliharaan: hanya penomoran versi dan catatan rilis, tanpa perubahan fungsi.

### Pemeliharaan
- Rilis pemeliharaan: hanya penomoran versi dan catatan rilis, tanpa perubahan fungsi

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.13.0...v0.13.1

## [0.13.0] - 2026-10-11

Skrip rilis otomatis, tab token API di Pengaturan, dan workflow CI untuk installer.

### Fitur baru
- Skrip rilis otomatis, tab token API di Pengaturan, dan workflow CI untuk installer ([`3c4584c`](https://github.com/friskipradana/y-panel/commit/3c4584c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.12.1...v0.13.0

## [0.12.1] - 2026-10-11

Rilis 3.0.0: pijakan awal seri 3.x.

### Pemeliharaan
- Rilis 3.0.0: pijakan awal seri 3.x ([`ea93612`](https://github.com/friskipradana/y-panel/commit/ea93612))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.12.0...v0.12.1

## [0.12.0] - 2026-10-11

2 perubahan, utamanya server Model Context Protocol (MCP) dan pengelolaan token API.

### Fitur baru
- **mcp:** Server Model Context Protocol (MCP) dan pengelolaan token API ([`59fe4c0`](https://github.com/friskipradana/y-panel/commit/59fe4c0))
- Jendela Pengaturan untuk preferensi desktop dan konfigurasi sistem ([`81feeb5`](https://github.com/friskipradana/y-panel/commit/81feeb5))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.11.1...v0.12.0

## [0.11.1] - 2026-10-08

2 perubahan, utamanya header menu profil dan integrasi ikonnya diperbarui.

### Peningkatan
- **taskbar:** Header menu profil dan integrasi ikonnya diperbarui ([`bd61486`](https://github.com/friskipradana/y-panel/commit/bd61486))
- **ui:** Tata letak dan perataan menu profil disesuaikan ([`d9b37fd`](https://github.com/friskipradana/y-panel/commit/d9b37fd))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.11.0...v0.11.1

## [0.11.0] - 2026-10-08

2 perubahan, utamanya palet perintah global untuk mencari dan membuka fitur dengan cepat.

### Fitur baru
- **ui:** Palet perintah global untuk mencari dan membuka fitur dengan cepat ([`b8c6237`](https://github.com/friskipradana/y-panel/commit/b8c6237))

### Peningkatan
- **ui:** Tampilan dan tata letak palet perintah dirapikan ([`4121d66`](https://github.com/friskipradana/y-panel/commit/4121d66))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.10.0...v0.11.0

## [0.10.0] - 2026-10-08

5 perubahan, utamanya sistem widget desktop dengan pemantauan CPU dan telemetri jaringan.

### Fitur baru
- **desktop:** Sistem widget desktop dengan pemantauan CPU dan telemetri jaringan ([`6832f35`](https://github.com/friskipradana/y-panel/commit/6832f35))
- **ui:** Pengaturan ulang tata letak widget yang lebih cerdas ([`5c03168`](https://github.com/friskipradana/y-panel/commit/5c03168))

### Perbaikan
- **widgets:** Ikon Globe yang tidak terpakai dihapus dari widget jaringan ([`d7a5880`](https://github.com/friskipradana/y-panel/commit/d7a5880))

### Peningkatan
- **ui:** Header widget disatukan, ukuran dan tinggi widget dirapikan, dan widget menempel ke grid ([`1b573ee`](https://github.com/friskipradana/y-panel/commit/1b573ee))
- **ui:** Widget memakai variabel sistem desain ([`955867c`](https://github.com/friskipradana/y-panel/commit/955867c))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.9.0...v0.10.0

## [0.9.0] - 2026-10-08

10 perubahan, utamanya lengkapnya antarmuka desktop: jendela, taskbar, dock, menu aplikasi, ikon desktop, layar kunci, dan menu profil.

### Fitur baru
- Lengkapnya antarmuka desktop: jendela, taskbar, dock, menu aplikasi, ikon desktop, layar kunci, dan menu profil ([`ab0522e`](https://github.com/friskipradana/y-panel/commit/ab0522e))
- Jendela Pengaturan, penyimpanan tema, dan dukungan dua bahasa (Indonesia dan Inggris) ([`d8f5814`](https://github.com/friskipradana/y-panel/commit/d8f5814))
- Jendela Cloudflare, Docker, Changelog, dan Log Sistem ([`e09c3d7`](https://github.com/friskipradana/y-panel/commit/e09c3d7))
- Halaman depan dengan pratinjau desktop interaktif ([`cb7ab5d`](https://github.com/friskipradana/y-panel/commit/cb7ab5d))
- Pengelola file aman dengan kontrol akses per peran dan akses root ([`1e16966`](https://github.com/friskipradana/y-panel/commit/1e16966))
- Dukungan PWA ([`49a7814`](https://github.com/friskipradana/y-panel/commit/49a7814))
- Dukungan SPA fallback pada proyek ([`1d23381`](https://github.com/friskipradana/y-panel/commit/1d23381))

### Perbaikan
- **auth:** Pengecekan sesi lebih tahan di StrictMode dan .env dimuat otomatis ([`8a2419b`](https://github.com/friskipradana/y-panel/commit/8a2419b))

### Dokumentasi
- Pedoman agent, alur kerja, dan spesifikasi sistem desain ([`883a0a1`](https://github.com/friskipradana/y-panel/commit/883a0a1))

### Pemeliharaan
- Perbaikan CI: lint Go tidak lagi menggagalkan build dan konfigurasi lint dirapikan ([`ceb191a`](https://github.com/friskipradana/y-panel/commit/ceb191a))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.8.0...v0.9.0

## [0.8.0] - 2026-04-27

Skrip pemasangan Linux otomatis, alat build PowerShell, dan penangan API V2.

### Fitur baru
- Skrip pemasangan Linux otomatis, alat build PowerShell, dan penangan API V2 ([`55daa30`](https://github.com/friskipradana/y-panel/commit/55daa30))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.7.1...v0.8.0

## [0.7.1] - 2026-04-27

Rilis pemeliharaan: hanya penomoran versi, tanpa perubahan fungsi.

### Pemeliharaan
- Rilis pemeliharaan: hanya penomoran versi, tanpa perubahan fungsi

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.7.0...v0.7.1

## [0.7.0] - 2026-04-27

Skrip build dan deploy otomatis untuk infrastruktur panel.

### Fitur baru
- Skrip build dan deploy otomatis untuk infrastruktur panel ([`3f0e661`](https://github.com/friskipradana/y-panel/commit/3f0e661))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.6.0...v0.7.0

## [0.6.0] - 2026-04-27

Skrip build dan deploy otomatis dengan pemasangan Linux jarak jauh.

### Fitur baru
- Skrip build dan deploy otomatis dengan pemasangan Linux jarak jauh ([`6cdcf0e`](https://github.com/friskipradana/y-panel/commit/6cdcf0e))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.5.0...v0.6.0

## [0.5.0] - 2026-04-27

Halaman depan dengan petunjuk pemasangan dan gaya khusus.

### Fitur baru
- Halaman depan dengan petunjuk pemasangan dan gaya khusus ([`9a77fd2`](https://github.com/friskipradana/y-panel/commit/9a77fd2))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.4.0...v0.5.0

## [0.4.0] - 2026-04-27

Skrip pemasangan Linux otomatis dan pembuat paket deploy.

### Fitur baru
- Skrip pemasangan Linux otomatis dan pembuat paket deploy ([`1a31eb1`](https://github.com/friskipradana/y-panel/commit/1a31eb1))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.3.0...v0.4.0

## [0.3.0] - 2026-04-27

Gaya global, skrip pemasangan Linux, dan komponen awal halaman depan.

### Fitur baru
- Gaya global, skrip pemasangan Linux, dan komponen awal halaman depan ([`8b0db55`](https://github.com/friskipradana/y-panel/commit/8b0db55))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.2.0...v0.3.0

## [0.2.0] - 2026-04-27

Gaya desktop dan sistem desain dengan Tailwind CSS, serta komponen halaman depan.

### Fitur baru
- Gaya desktop dan sistem desain dengan Tailwind CSS, serta komponen halaman depan ([`b5d2e34`](https://github.com/friskipradana/y-panel/commit/b5d2e34))

**Semua perubahan**: https://github.com/friskipradana/y-panel/compare/v0.1.0...v0.2.0

## [0.1.0] - 2026-04-27

11 perubahan, utamanya arsitektur panel dengan agent Go sebagai backend, dasbor React sebagai frontend, dan pemasang Linux.

### Fitur baru
- Arsitektur panel dengan agent Go sebagai backend, dasbor React sebagai frontend, dan pemasang Linux ([`250340a`](https://github.com/friskipradana/y-panel/commit/250340a))
- Desktop berjendela: manajer jendela (seret, ubah ukuran, urutan lapisan), taskbar, dock yang menyembunyikan diri, dan penyimpanan status jendela ([`499a29b`](https://github.com/friskipradana/y-panel/commit/499a29b))
- Sistem masuk dengan sesi, layar login, dan peran pengguna ([`f96ddd7`](https://github.com/friskipradana/y-panel/commit/f96ddd7))
- Jendela Docker: kontainer, image, deploy, dan pengelolaan sumber daya ([`71fd593`](https://github.com/friskipradana/y-panel/commit/71fd593))
- Jendela Pengelola File dan editor file dengan banyak tab dan operasi berkas ([`8896ebe`](https://github.com/friskipradana/y-panel/commit/8896ebe))
- Terminal host berbasis xterm.js dengan banyak tab dan preset perintah ([`b557808`](https://github.com/friskipradana/y-panel/commit/b557808))
- Integrasi Cloudflare: domain, catatan DNS, dan tunnel ([`dde7c33`](https://github.com/friskipradana/y-panel/commit/dde7c33))
- Jendela Proyek, Pengaturan (DNS, database, sistem), dan ringkasan sistem ([`74d32d9`](https://github.com/friskipradana/y-panel/commit/74d32d9))
- Isolasi akun OS per pengguna, taskbar dengan pemantauan sistem langsung, dan notifikasi ([`86de72d`](https://github.com/friskipradana/y-panel/commit/86de72d))
- Skrip build dan deploy PowerShell serta skrip pemasangan Linux otomatis ([`373fbdb`](https://github.com/friskipradana/y-panel/commit/373fbdb))

### Dokumentasi
- Lisensi penggunaan publik, panduan kontributor, dan aset merek di README ([`cb4b26b`](https://github.com/friskipradana/y-panel/commit/cb4b26b))
