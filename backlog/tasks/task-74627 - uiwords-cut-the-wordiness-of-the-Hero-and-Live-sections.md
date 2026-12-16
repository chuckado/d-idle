---
id: TASK-74627
title: 'uiwords: cut the wordiness of the Hero and Live sections'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:49:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68873000
card: "uiwords"
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/lib/panels/away.dart"
  - "ui/lib/panels/health_strip.dart"
  - "ui/lib/panels/progress_panel.dart"
  - "ui/lib/panels/whyline.dart"
  - "ui/lib/panels/section_bits.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner report 2026-12-16 with two screenshots: sections are extremely wordy. Seen: Live (Since you left paragraph, health strip with a Merc line, Losing about 19 life a minute, Res line, Progress sentence, Level 12 to 13 sentence, Str line) and Hero (Mercenary lines twice, claim refusal text, Quest card with three sentences, Loadout paragraph with a repeated line, Barbarian Frenzy with three near-identical level lines, Codex rows with a default word and a sentence each). First pass: UI-side choices only (what is shown, collapse, order). Where the wording is the bot's wire text, list it in the report; word changes in internal/watch are an api card, not here. Needs an owner look at the result, not a design on its own: keep the change small and reversible. Check the ui design principles (Live hero = video first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Hero and Live show one short line per fact: no repeated sentence (the loadout paragraph repeats 'Your hero follows its example for now'), no explanation sentence under a number; long text moves behind an expand control or is dropped
- [ ] #2 A before and after screenshot pair from the fixture viewer is in the result, line counts of the Hero page given
- [ ] #3 Goldens regenerated for the changed panels only; ui/tools/gates.sh --fast green
<!-- AC:END -->
