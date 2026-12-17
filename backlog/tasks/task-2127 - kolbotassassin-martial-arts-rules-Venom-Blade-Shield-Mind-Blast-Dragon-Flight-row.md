---
id: TASK-2127
title: 'kolbotassassin: martial arts rules, Venom, Blade Shield, Mind Blast, Dragon Flight row'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 751000
card: "kolbotassassin"
branch: agent/kolbotassassin
lane: next
ship: on
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
owns:
  - "data/capabilities/capabilities.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Assassin rows from Attacks/Assassin.js and SoloPlay AssassinAttacks.js: Venom and Blade Shield in precast (597-603), Cloak of Shadows with exclusions for lone main bosses (124-165), Mind Blast at casters (12-32). The martial build already lists Dragon Talon, Tiger Strike, Cobra Strike, Venom and Cloak of Shadows. Capability table rows are owned by skb-unsupported; coordinate before editing. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Dragon Flight capability row added (the only skills.txt skill missing from the table)
- [ ] #2 Blade Shield row kind fixed so it can sit in a buff group
- [ ] #3 Charge up and kick behaviour of martial skills seen live once
- [ ] #4 Cloak of Shadows exclusion list as row data
<!-- AC:END -->
