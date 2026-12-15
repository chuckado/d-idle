---
id: TASK-1793
title: 'linuxtray: Linux tray icon (StatusNotifierItem over a stdlib D-Bus client)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T13:37:00Z'
labels:
  - ops
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 754000
card: "linuxtray"
no_milestone: "follows the standalone tray line"
branch: agent/linuxtray
lane: next
verified: offline
owns:
  - "internal/dbusmini"
  - "cmd/didlebundle/tray_windows.go"
  - "cmd/didlebundle/tray_test.go"
  - "docs/standalone-bundle.md"
  - "cmd/didlebundle/tray_linux.go"
  - "cmd/didlebundle/tray_linux_test.go"
  - "cmd/didlebundle/tray_model.go"
  - "cmd/didlebundle/tray_model_test.go"
  - "cmd/didlebundle/tray_other.go"
  - "cmd/didlebundle/tray.go"
  - "cmd/didlebundle/main.go"
  - "docs/research/linux-tray-2026-12-05.md"
  - "docs/tray-model.md"
evidence: "go test -p 1 ./internal/dbusmini/... ./cmd/didlebundle (race on dbusmini); private dbus-daemon test + busctl; didle tray run on a private bus read with busctl; GOOS=windows and darwin vet"
result: "internal/dbusmini: stdlib D-Bus client (wire, auth, calls, exports, properties), fakebus test double, sni: StatusNotifierItem + dbusmenu. didle tray model --json (docs/tray-model.md) is the one menu policy; the Linux tray (tray_linux.go) and the Windows tray (tray_windows.go, now persistent: stays after Stop, ends on Hide, tray off, logoff) draw it: status line, Start, Stop, Open the dashboard, logs, Start at login, Hide/Quit. Verified offline: wire golden vectors, fake bus, whole tray against a fake bus, real dbus-daemon on a private socket with busctl. NOT verified: any real KDE or GNOME desktop, the Windows tray changes (cross-compile and vet only), the icon look."
controls: "free: a tray icon only shows and starts or stops the launcher through didle's own commands; it adds no gameplay control"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner request 2026-12-05, a tray icon to start and stop d.idle on Linux (and Mac). The module is stdlib only, so the D-Bus client is written here. Done when: the tests below pass offline and the private-bus integration test passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stdlib D-Bus client (internal/dbusmini) with golden wire tests
- [x] #2 StatusNotifierItem and dbusmenu on a fake bus and on a private session bus
- [x] #3 didle tray model --json, schema in docs/tray-model.md
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
