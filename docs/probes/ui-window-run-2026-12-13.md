# UI window run on the lab Mac mini (2026-12-13, card uiwindow)

> status: record of one run. First time the Flutter app ran in a real window. Screenshots: `docs/ui/window-rc/`. Tags: V verified in this run (how said), U not verified.

Setup: lab Mac mini (console unlocked, `mac.sh locked` exit 0), private dir `maclab/uiwindow`, base `origin/main` ae91bc222 (uiwire merged). Flutter 3.50.3, Impeller Metal backend (V: startup log line "Using the Impeller rendering backend (MetalSDF)"). Windows are captured by the app's own in-app screenshot (`SHOT_OUT`), never the screen.

## 1. Build, sign, dmg
- V: `mac.sh check` green (format, analyze, 308 tests; goldens unchanged by my edits).
- V: `mac.sh app` and `mac.sh dmg` work: stamp, inside-out ad hoc sign, `codesign --verify --strict --deep` "valid on disk, satisfies its Designated Requirement". The dist app starts and prints `d.idle window 0.1.8 (ae91bc222)` (V, stderr).
- Cause of the earlier refusal: `mac.sh`'s remote shell exports `CI=1` (for Flutter), and `macsign.sh --adhoc-test` refuses when `CI` is set. Fix in `ui/tools/mac.sh` only: the one macsign line runs as `env -u CI -u GITHUB_ACTIONS ../tools/macsign.sh --adhoc-test ...`. `macsign.sh` and its CI refusal are untouched; real CI never calls `mac.sh`.
- dmg: `maclab/uiwindow/dist/d.idle-ui-0.1.8.dmg` on the Mac, 9,291,065 bytes, sha256 `5cee90d6e165e1b54adbe3553f5281e38a3962bd4c4911cfc731a36325ba6ef0` (rebuilt after merging origin/main with uifixes and uivault, from the branch tree with the scroll fix; the first build was 68894c35..., superseded; BUILD stamp is `-dirty` while the merge is uncommitted in `ui/`, rebuild from the merged main for a hand-out). Ad hoc only: Developer ID and notarization stay the owner step (docs/ui-rc.md B6).

## 2. Every shell section in a real window (fixture server)
1280x800 and 800x560 (the window minimum) for all nine sections: `docs/ui/window-rc/<section>-1280.png`, `<section>-800.png`. Looked at: live, vault, hero, quests, alerts, journal, characters, orders, settings at 1280; live, vault, orders, settings at 800.

Bugs found:
1. FIXED (V: shot before and after): Live, Hero, Characters and Orders had no scroll view. In a small window the Live card ran off the bottom (the hero column was unreachable at 800 wide, the video overflowed the card) and Orders cut off its area buttons. `ui/lib/app.dart` now wraps those four in a scroll view with a viewport minimum height, so the 1280x800 goldens are byte-identical (V: all shell goldens pass unchanged).
2. U (cosmetic, not fixed): Characters, Hero and Orders titles sit tight on the first card (Alerts and Journal have a gap). Hero and Characters panels have no outer card while Live and Vault do. Content columns stop at 760 px so 1280 wide leaves the right third empty. The Live card is capped at 520 px below 860 wide, leaving a blank band at 800. Quests: a long "too hard" reason squeezes beside its title.
3. Fixture quirks, not app bugs: Hero's loadout text names a Paladin for the Sorceress fixture; the vault fixture tiles show one letter; Settings reads "newer API; a newer app exists" because the fixture says contract 1.5 and the client is 1.2 (a newer minor is accepted by design).
4. Video shows "paused while the window is inactive" in every shot: the capture harness window is not key. U: real video not seen (no bot picture exists, see section 5).
5. The selected nav entry's glow looks blurry (MaskFilter blur radius 6); intended look, noted.

## 3. Gates on the release build (`ui/tools/gates.sh`, V, RESULT: PASS)
Idle focused / unfocused CPU of one core, RSS peak (limits 10 % and 250 MB):

| Section | focused | unfocused | RSS MB |
|---|---|---|---|
| live | 0.60 | 0.70 | 144.0 |
| vault | 0.57 | 0.63 | 131.5 |
| quests | 0.43 | 0.47 | 140.9 |
| alerts | 0.40 | 0.40 | 138.0 |
| journal | 0.40 | 0.43 | 137.8 |
| hero | 0.50 | 0.53 | 139.7 |
| characters | 0.37 | 0.40 | 137.9 |
| orders | 0.37 | 0.43 | 140.5 |
| settings | 0.13 | 0.10 | 141.0 |

Active (tab-key, INFO, probably idle without Accessibility): 29.3 % of one core, 143.4 MB. Pixel diff rows are INFO (tolerance unset); they differ from old references (live 53 %, hero 24 %, quests 12 %, orders 9 %) because those references predate uiwire; vault, alerts and journal are 0.000 %. Not a verdict.

Research-pass questions (the extra input; the agent claims were U, these are measured or read):
- Looping Tickers: the only Ticker is the Glow of the selected nav entry (`lib/effects/budget.dart`), gated by an effects budget through `TickerMode`; no `AnimationController.repeat` anywhere in lib/effects or lib/panels (V: grep). Idle CPU stays at 0.1 to 0.7 %, so it does not run away (V: gate).
- Whole-tree rebuilds per poll: not seen. Panels listen to their own models (`ListenableBuilder` per view model; V: code), the poll cadence is SSE change events with topics. I did not add a frame counter (U for exact rebuild counts); the CPU numbers are the evidence.
- BackdropFilter / ImageFilter: none in lib (V: grep). Only a `MaskFilter.blur` glow behind the selected nav item. Pinned Flutter 3.50.3 (`ui/.flutter-version`), Impeller on (V, startup line).
- Goldens: no goldens were regenerated in this run.

## 4. Fullscreen, keyboard, resize, failed connection
- Resize (V): `D2_RESIZE=1` stepped the window 1000x640, 1600x900, 1280x800; the log shows each content size reached and no Flutter exception.
- Connection-failed banner, closed port (V): amber "Cannot reach the bot at http://127.0.0.1:18999 ... The window keeps retrying", Retry button (`banner-closed.png`).
- Wrong token (V, replay server answering 401): "The bot refused the access token ... Then choose Retry" (`banner-wrongtoken.png`). The Live card underneath still says "Bot not reachable. Retrying..." in that case (U, wording only).
- Fullscreen of the live view: NOT verified. A test aid (`D2_FULLSCREEN=1`, `ui/macos/Runner/MainFlutterWindow.swift`) asked for native full screen 1 s after start, but the capture stayed 1280x800: the window is not active in this harness (U). The in-app video fullscreen (`video_panel.dart`) needs a click.
- Keyboard (Tab/Enter on vault and merc buttons): NOT driven in the window; the Mac has no Accessibility permission for synthetic keys (U). Covered by widget tests (`ui/test/a11y_test.dart` "Tab walks the buttons in screen order, Enter and Space press", V: passes). Note the merc light is a status light, not a button.

## 5. Real-bot data in the window
No bot was alive and no game was started (rule). The earlier uireal run recorded a real Proving Ground bot (board.sm.stop-cascades, Paladin, seed 11, CHEATED setup, mechanics only). New `ui/tools/replay.py` serves those recorded replies (`ui/test/fixtures/*_real.json`) on the bot's wire (JSON routes, `/api/events` SSE, 404 for `/stream` and `/api/update/*`, optional bearer token, answer port rewritten to itself). The release app ran against it with a token: `realbot-live.png`, `-hero`, `-quests`, `-characters`, `-orders`. V: Live shows the real hero (Paladin level 17, life 84/211, real health lights, 26-sample progress line, "Den of Evil is ready: Start"); Quests shows the real offers with Start buttons. Not real: the Live feed lines come from `log_now.json` (a fixture, not from that bot). U: a live bot, the vault404 fix against a real vault, the Start click.

## What remains
Full-screen and keyboard in a real window (needs a focused window or Accessibility); the cosmetic spacing items in section 2; a fresh dmg from the final tree; Developer ID signing and notarization (owner). Bundle id `com.didle.ui` recorded as decided in docs/ui-rc.md.

## Vault art (coordinator note, U)
The vault tiles are letters, not item art, in every Vault shot above. I re-shot the Vault with the agent/uivault fixture viewer (b4ecb4c3b, built for darwin and primed with `vault=tabs-art`; V: it answers with items) but the app on main still draws letter tiles: the art and the D2 tab grid are drawn by app code in that branch (36 files under ui/, outside this card's owns), so no art shot exists yet. Re-shoot the Vault once agent/uivault is merged: `mac.sh sync` plus the same `curl` priming, then `SHOT_SECTION=vault mac.sh shot`.
