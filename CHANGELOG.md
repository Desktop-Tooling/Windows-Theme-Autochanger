# Changelog

Notable functional changes to Windows Theme Autochanger are listed here.

## 2026-12-07 — Standardized Updates & Diagnostics settings

- Integrated `github.com/dev-centr/app-essentials/packages/go/appessentials` into a dedicated `Updates & Diagnostics` native `walk` window with service status probing, pre-apply service stop hook, verified updates, rotating logs, redacted debug info copy/export, and GitHub CI/Release workflows emitting `latest.json`.

## 2026-09-07 — Antora product documentation

- Added a continuously published Antora component for the Desktop Tooling docs hub.
- Documented the scheduled theme service, tray controls, and Go build entry point.
- Linked the public README to the new component.

Details: [Antora product documentation](changelog/2026-09-07%20-%20antora%20product%20documentation.md)

## 2025-02-20 — Project layout and Writerside docs

- Moved application sources under `src`.
- Added the existing Writerside documentation project.

## 2025-01-06 — Initial application

- Introduced the Windows theme scheduling application.
