---
id: TASK-74398
title: 'uivaultart: Flutter vault shows item art on a D2 tab grid'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T21:06:00Z'
updated_date: '2026-12-15T21:26:00Z'
labels:
  - watch
  - bug
dependencies: []
priority: medium
ordinal: 68743000
card: uivaultart
no_milestone: "UI polish after the 2026-12-13 window run"
branch: agent/uivault
lane: next
verified: U
evidence: "merged via queue #3205 (commit ab3347c, 2026-12-13); not verified live"
result: "Squares: fixture viewer serves art only with a Referer fx variant and fixture rows carry no art or tabs (docs/ui-vault.md); app auth and key rule are fine. Vault now draws tab grid with footprints, art, no-art look, miss retry. Verified on the lab Mac in tests and goldens (not live, no real bot)."
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/art/art_cache.dart"
  - "ui/test/art_test.dart"
  - "ui/test/vault_tabs_test.dart"
  - "ui/test/vault_golden_test.dart"
  - "ui/test/fixtures/vault_tabs.json"
  - "ui/test/goldens/macos"
  - "docs/ui-vault.md"
  - "tools/uishots/fixtures_phone.go"
  - "tools/uishots/fixtures_vaulttabs_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the plain squares diagnosed and proved by test
- [x] #2 Vault draws the open tab as a cols x rows grid, items at their w x h footprint with art, tab strip
- [x] #3 Art misses retry; no-art look is not a bare square
- [x] #4 Tests and goldens pass on the lab Mac
<!-- AC:END -->
