---
id: TASK-74415
title: 'uilicense: bundle the Plex OFL text and show licences in the app'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T23:41:00Z'
updated_date: '2026-12-15T22:29:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: medium
ordinal: 68751000
card: "uilicense"
no_milestone: "RC blocker, OFL compliance"
branch: agent/uilicense
lane: next
verified: U
evidence: "merged via queue #3220 (commit 48dcb36, 2026-12-13); not verified live"
owns:
  - "ui/pubspec.yaml"
  - "ui/lib/main.dart"
  - "ui/lib/app.dart"
  - "ui/lib/panels/licenses.dart"
  - "ui/test/licenses_test.dart"
exclusive: []
result: "Plex OFL asset declared, registered as IBM Plex Sans, Licences button in the About line opens an in-app view (no Material, so no showLicensePage). mac.sh check passes, release bundle holds the identical asset and NOTICES.Z. Not verified in a real window."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 OFL text is a declared asset and registered with LicenseRegistry as IBM Plex Sans
- [x] #2 AboutLine has a Licences button that opens an in-app licences view
- [x] #3 Test: registry holds the Plex OFL entry with the Reserved Font Name clause
- [x] #4 mac.sh check passes; release bundle contains the licence asset
<!-- AC:END -->
