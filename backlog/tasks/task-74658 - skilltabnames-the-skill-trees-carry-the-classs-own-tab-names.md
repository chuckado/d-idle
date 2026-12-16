---
id: TASK-74658
title: 'skilltabnames: the skill trees carry the class''s own tab names'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T18:34:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68889000
card: "skilltabnames"
branch: agent/skilltabnames
lane: next
verified: U
owns:
  - "internal/skilltree/skilltree.go"
  - "internal/skilltree/skilltree_test.go"
  - "docs/skilltrees.md"
exclusive: []
contracts: []
result: "merged, not verified live. skilltree.Tree.Name (omitempty) from charstats StrSkillTab[page-1] through data.DB.Text minus the '+%d to ' prefix; the mapping is V on the real 1.14d tables for all 7 classes (not the classIndex*3+page guess). A name whose text is also the text of another tab key is hidden: on the real tables that hides Paladin page 1 (table text 'Summoning Skills', the Combat tab: gap is U, no source of 'Combat Skills' proven) and, as a side effect, the correct Necromancer page 3 and Druid page 1; the other 18 pages show their names. Caller must set Tables.TabKeys = skilltree.TabKeysOf(db.Classes) (api lane)."
evidence: "go vet ./internal/skilltree; go test -p 1 ./internal/skilltree (TestTabNames, Paladin and Sorceress); one-off probe of LoadInstall on the worker host's own MPQs, not committed"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner game-look principle: the skill screen should show the game's tab names, not 'Tree N' (uiskills TASK-74649 shows Tree 1 to 3 because the wire carries only the tab number). Source facts (V, read in docs/skilltrees.md line 29): the string table has StrSklTabItem1 to 21 ('+%d to Combat Skills', 'Offensive Auras', ...) read at runtime, but they belong to the +skills item property ordered per class group, and no table maps a class page to one (U). Starting hypothesis (U, to prove or refute on the real tables with the repo's own tools, read only): key index = classIndex*3 + page, classes in the game's order Amazon, Sorceress, Necromancer, Paladin, Barbarian, Druid, Assassin. Also check skilltabs in the skills table / charstats (a 'StrClassOnly' or 'SkillTab' column) before guessing; Text names are fine, no copied art. Game data is on the worker host: any read there follows the private lab rules. Chain bottom-up: this card (bot), skilltabapi (api, shape goldens), uiskilltabs (ui).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 skilltree.Tree gains an additive name (omitempty) = the in-game tab name (Paladin: Combat Skills, Offensive Auras, Defensive Auras), read at runtime from the string table of the user's own game data (data.DB.Text), never a copied list of names in the repo
- [x] #2 The mapping from class and page to a string key is stated with its source and tagged V (read from the real 1.14d tables on a class of each tab count) or U; if it cannot be proven, the name stays empty and the card says so
- [x] #3 Test with fake tables for two classes (Paladin and Sorceress); docs/skilltrees.md 'Tab names' paragraph updated
<!-- AC:END -->
