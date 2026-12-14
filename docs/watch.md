# d2watch: view-only web viewer of the game instances (agent WATCH)

`cmd/d2watch` (Go, stdlib, embedded `web/`), `tools/watch.sh`. Runs ON the worker host as a transient user service (`d2watch.service`).
`tools/watch.sh start|stop|status|url`. `url` prints `http://worker.example:8890/?token=...` (token in `~/.config/d2watch/token`
on the worker host, mode 600, random, never logged; the first valid `?token=` sets a SameSite=Strict cookie so images and streams need no token).
Flags: `-addr :8890` (token required unless loopback), `-fps 4`, `-capture-conc 3`, `-capturer import|ffmpeg` (default import), `-conf`, `-token-file`.
Capture and streaming are `internal/viewport` (docs/viewport.md); d2watch only discovers windows and samples metadata.

## What it does
- Discovery every 3 s: `mem.FindGamesFor("")` + `mem.ProcInstance` (same markers as tools/game.sh; unmarked = i0), agent names from
  `tools/instances.conf`, display `:100+N` (i0 = `:1` with the xauth file of the desktop), window id by `xdotool search --name "^Diablo II$"`,
  helper = TCP connect to 127.0.0.1:47012+N. Tiles appear/disappear by themselves.
- Capture ONLY the game window (`import -window <id> -quality 65 jpg:-`), never the root window (i0 is on the user's real desktop).
  Lazy: only while a stream is open or `/frame` was requested in the last 3 s; one capture in flight per instance, at most 4 fps each,
  frames cached and shared by all viewers, global limit of 3 concurrent captures.
- Endpoints (GET/HEAD only, anything else 405; no input path exists): `/` page, `/api/instances`, `/frame/<id>.jpg`, `/stream/<id>.mjpg`.
- Metadata (read-only `/proc/<pid>/mem` via internal/mem + internal/d2: State, Player, Mouse) is sampled (mouse 10 Hz, player 2 Hz) only while
  the API was polled in the last 5 s. Without ptrace the instance degrades to capture-only (`mem: "denied"`). No game locks are taken.
- Page: auto-fit grid, cursor dot + 4 s fading trail from the game's own mouse position, amber flash on a mouse jump > 220 px, red flash on a
  life drop (>= 5 % max life), click to enlarge (other streams are disconnected), Esc back, Pause (drops streams and polling), theme toggle.

## Verified live (the worker host, 2026-10-28)
- ptrace via `worker-sudo run d2lod-bot -- setcap cap_sys_ptrace=ep` works under the user service (mem "ok" for i1..i5).
- Frames are valid JPEGs (about 35 KB at q65, 800x587), MJPEG stream delivers about 4 fps, API shows character/level/area/life/mana/mouse.
- CPU cost of the whole service cgroup (server + import children), the worker host load average about 30: no viewer 0.3 % of a core;
  1 viewer with 5 tiles about 37 %; 5 viewers (25 streams) about 46 %; 1 enlarged tile about 10 %. About 22 ms CPU per capture.
- Page rendered in headless Firefox (5 tiles, dots, labels, bars).

## Gotchas
- The worker host's firewalld blocks 8890 from the LAN until `! pkexec firewall-cmd --permanent --add-port=8890/tcp && pkexec firewall-cmd --reload`
  is run on the worker host (not done by the tools; no worker-sudo use beyond the setcap). Until then use `ssh -L 8890:127.0.0.1:8890 worker`.
- Dead end: the first capture scheduler queued a new capture per tick when one was slow and ran captures back to back; now one in flight per instance.
- The black rectangle in the top-left of each frame is in the game's own Xvfb output (also in `tools/shot.sh`), not an artifact of d2watch.
- Area names are from memory (levels.txt order), UNVERIFIED beyond area 1.

## Video hang with a browser left open (VIEWHANG)

Capture was already one shared loop per instance (`viewport.Stream`), idle-stopped, so open tabs do not multiply
capture cost (V: code read; the worker host d2watch at 18 h uptime: 20 MB RSS, 3 fds, no leaked ffmpeg/import).
Likely cause (U, browser behaviour not reproduced live): a hidden/throttled tab stops draining the MJPEG
response, the 5 s write deadline fires, the server returns cleanly, and the `<img>` fires `load` (not `error`)
and freezes on its last frame; the old client only retried on `error` and never paused on `document.hidden`.
Changes: `cmd/d2watch/stream.go` per-client writer (3 s write deadline, latest-frame-wins via `Stream.Next`,
max 24 viewers -> 503 + Retry-After, one stats log line per client: frames/skipped/KiB/reason); `app.js`
reconnects on `load` and `error` with 1..30 s backoff, drops streams when the tab is hidden and resumes on
`visibilitychange`. Test: `go test -race -count=1 -p 1 ./cmd/d2watch` (fake never-reading client is dropped,
capture stops, cap enforced). Deploy: rebuild d2watch and restart the user unit on the worker host (not done here).

## Idle CPU burn (D2WATCHCPU)

Evidence (V, the worker host read-only, 2026-10-30): the live `d2watch -addr :8890` (transient user unit `d2watch`, Nice=10,
CPUQuota=100%) showed ps pcpu 70.0 over 26 h; per-thread `top -H`: all 20 threads busy, 4 running; 6.1M utime ticks
(self, not children), 17 fds, 15 MB RSS, one Waterfox tab connected (2 sockets: API poll + stream). No import/ffmpeg
children running, so the cost was in-process.
Measured on a scratch copy (`/tmp/d2watch-test`, port 18890, pprof 18891, API polled at 4 Hz plus two MJPEG streams):
0.6-0.8% of a core. So the sampler, API and normal streaming are cheap; the burn needs a state the fresh copy lacks.
Root cause (V by regression test, not by live profile): `serveStream` looped on `Stream.Next`. When an instance
disappears, `registry.discover` calls `Stream.Close`; `Next` then returns "closed" instantly, the loop saw an error,
found a cached frame, and `continue`d: a hot loop for as long as the browser kept that `<img>` connection open.
A second bug hid it: the idle-timeout test used `ctx.Err()` after `cancel()`, which is always non-nil.
Fix: `Stream.Closed()` (viewport), `Close` now wakes waiters, `serveStream` returns on closed and tells a real
timeout via `errors.Is(err, context.DeadlineExceeded)`. Test `TestClosedStreamEndsResponse`.
CPU estimate: ~70% of a core with a stale stream -> ~0.7% (the measured scratch figure). A pprof endpoint is now
available opt-in: `-pprof 127.0.0.1:PORT` (default off).

Redeploy (main agent; not done here): `tools/watch.sh start` does it all (builds, stops the unit, token check,
scp to `~/d2lod-live/watch/d2watch`, `worker-sudo` setcap cap_sys_ptrace, `systemd-run --user --unit=d2watch ...`).
The old binary is kept by hand as `d2watch.prev`. Verify: `tools/watch.sh status`, then after a few minutes with the
board open `ps -o pcpu,cputime -p $(pgrep -x d2watch)` should show low single digits.

## Item choice (card choiceui, 2026-12-07; offline only, U live)

The player picks the item for Charsi's imbue, Larzuk's sockets and Anya's personalize (design `docs/design/imbue-socket-ui-2026-12-07.md` section 4; routes in `docs/questboard.md` "Item choice"). Files: `web/panels/quest-board/choice.js` (words, the sheet, the confirm dialog, the posts), used by `quest-strip` (the Live tile says "Choose your imbue", "Waiting for you: choose the imbue", buttons "Choose an item" and "Decide later") and `quest-board` (the Live card above the list while `choice` waits, and the Journey row's standing button "Use your imbue" / "Use your sockets" / "Personalize an item", also after Decide later: "Reward unused, you can use it any time").
- The sheet is a radiogroup of candidate cards (name, quality, slot, pack or worn, "Now" stats, "The reward adds", the roll pool, warnings, and the gear score as "Score hint +12.4 (guide only)" with its basis in an expander). Nothing is preselected or called recommended; the sort key (hint, slot, name) is printed so the order is not read as advice.
- "Choose this item" opens an alertdialog ("Imbue this item? This cannot be undone.", the item, "This is permanent"); default focus Back, Tab stays inside, Escape closes only the dialog. Only its second button posts `choose` with `{chunk, item, nonce, confirm:true}`. "Decide later" posts `choose/skip` and never uses the reward; "Cancel this choice" posts `choose/cancel` while the pick is only queued.
- A new nonce or a missing candidate while the sheet is open drops the selection and says "The list changed (an item moved or was sold)". Typed refusals (`list_changed`, `not_a_candidate`, `choice_taken`, `reward_spent`, `choice_unavailable`, `already_applied` and the game's `not_in_range`, `reward_unavailable`, `cursor_busy`) have their own words in `REFUSAL`; a queued pick reads "Your hero will walk to <NPC> first". A polite live region announces results. Targets are 44 px; the sheet is the panel's tile sheet (the shell owns overlays; it covers the tile, or floats over a short one).
- Tests: `choiceui_test.go` with `testdata/choiceui/choice_ui.mjs` (stub DOM, fixture `choice-view.json`). No screenshot, no live run: the real rendering (the fixed overlay inside a drawer or the strip tile) is U.

## Native client additions (card apiadd, 2026-12-11; all additive, offline only)

Cheap cards of `docs/research/flutter-client-api-gaps-2026-12-10.md` (A1 to A8, A10, A11; A4 and A5 in part). The web page keeps working unchanged: no existing field changed meaning, the goldens only gained fields (checked by diffing the parsed JSON with the new keys removed). Tags: V = test in `internal/watch/apiadd_test.go`, S = ported by reading the page JS, U = not exercised live.
- Contract version (A1, V): `GET /api/config` carries `contract` ("1.7") and `contractMin` ("1.0"), major.minor. Minor grows with every additive change (field, route, event topic); major only with a breaking one. A client refuses a server whose `contractMin` is above what it knows and tolerates unknown fields. The manifests (`watch.layout/1`, `watch.panel/1`) keep their own schema strings; versioned and additive only (ui-compat promise).
- SSE topics (A3, V): the `change` event is `{"schema":"watch.event/1","seq":N,"topics":[...]}` with the union of the topics of all bumps since the client's last event, sorted: `hero`, `glance`, `orders`, and (contract 1.2) `vault`, `quests`, `alerts`. Contract 1.3 (card apisse, V `TestNeedsChangeBumpsGlanceTopic`): `glance` also fires when the needs rows of the pluggable sources change (a probe on their id, kind, severity and text; the hub-side question rows already bumped it). The last three come from probes (`Hub.AddProbe`, mounted with the routes): every `ProbeEvery` (500 ms) an open stream compares the vault store version, the quest board fingerprint (offers, quests, running, awaiting, choice, hand-in, needs; no clock fields) and the newest alert seq, and bumps the topic when one moved. A gap longer than 64 bumps names every topic. `hello` is unchanged without a cursor. The page ignores `topics`. U: a quest field that changes every tick would make `quests` fire every pass.
- SSE resume (contract 1.4, card apiresume, V `TestEventsResume*`): `GET /api/events` reads the cursor from the `Last-Event-ID` request header (what EventSource sends on reconnect), else `?since=N`; a value that is not a decimal number is ignored (no cursor, the stream is as before). With a cursor inside the 64-bump ring, `hello` gains `"resumed":true` and one `change` event per retained bump after the cursor follows, oldest first, each with its own `id`, `seq` and the one topic of that bump; then the stream continues live. A cursor older than the ring, or ahead of the head (the engine restarted and its counter began again), gives `hello` with `"gap":true` and one `change` at the head naming every topic: the client re-reads everything. `hello.seq` is always the head. Clients that know nothing of 1.4 ignore the extra keys. `/api/log` rows have carried `seq` since 1.2 (per tab, counted from 1 at engine start; NOT the SSE sequence: the SSE ids count Hub bumps, the log numbers count rows of one tab), and `?since=` on `/api/log` takes that row number.
- Update status channel (contract 1.5, card apifields, V `TestAdapterStatusChannel`, `TestStatusChannelJSON`): `GET /api/update/status` gains `channel` ("stable" or "rc"; the `update_channel` setting of the bundle updater, empty setting reads as "stable"; omitted by the container updater). Additive and read only. There is deliberately NO `dataDir` field: the data folder is an absolute path under a home directory, the dashboard is reachable from the LAN and a phone, and the path is private. A client that needs to show where data lives says "next to the app" or asks the local launcher; never over the API.
- Item tooltip text (A4 in part, S): `GET /api/vault/item/<id>` carries `tipView` `{cls, title, lines[{k,t}], badges[]}`, the Go twin of `build()` in `web/inventory-tip.js` for the table-built branch (the vault has no game tip text, durability or mark, so badges is empty). `cls` is a colour role (`q-unique`, `q-low`), never a hex. NOT done: `tipView` on `/api/inventory` items (game tip text, durability, marks) and the exact sell quote (the page's `quote` is fetched separately).
- Quest wording (A5 in part, S): `GET /api/quests` carries `words` `{caption, strip{kind,label,head,sub}}`, the stateless part of `captionOf` and `stripModel` in `web/panels/quest-board/panel.js`. The page-local memory (a hand-in the player just pressed, a local error) and the item-choice words (`choice.js`) are not served: kind `choosing` carries only its label. `TestQuestWordsMatchThePage` runs the page's own functions under node on Sorceress and Paladin views and compares (skipped without node). NOT done: per-quest `word` and `buttons[]`, `board`, `boss`.
- Item-choice words (contract 1.2, S): `words.strip` of kind `choosing` now carries `head`, `sub`, `primary` ("Choose an item") and `secondary` ("Decide later"), and `words.choices[]` one `{quest, chunk, title, button, status, line}` per choice (`choice.js` `titleOf`, `buttonOf`, `statusLine`, `lineOf`). `TestQuestChoiceWordsMatchThePage` runs the page's functions under node on Sorceress and Paladin views, waiting and deferred.
- Log cursor (A7, V): `GET /api/log` rows carry `seq` (their place in the tab's order, newer is larger; numbered the first time an id is seen) and the reply carries the tab's newest `seq`; `?since=N` returns only newer rows. The counter restarts with the engine, so a reply `seq` below the client's cursor means start over.
- Engine block (A10, V): `GET /api/characters` and `GET /api/config` carry `engine {state:"restarting", reason, to, since}` between a switch or create leaving the game and the restart; absent otherwise.
- Reference tables (A2, A6, A8, A11): `docs/watch-api.md` (vault query parameters, needs kinds, refusal codes, formatting), shapes in `internal/watch/testdata/contract/*.shape` (a reply may add paths, never lose one; `UPDATE_CONTRACT=1` rewrites). Tests walk the code against the doc (`apidocs_test.go`).
- Skipped: A9 (the passcode bearer path is owner-visible).
- First Flutter slice map (card apislice1, 2026-12-11, S: read in this tree, nothing new was needed in Go): Live hero status = `/api/hero` + `/api/glance` + `/api/uptime` (`deaths` is the run's death count; the four-ideas spike's "deaths n/a" was a missed read, not a gap); Vault grid and tooltips = `/api/vault` (query parameters in `docs/watch-api.md`) + `/api/vault/item/<id>` `tipView`; inventory tooltips = the `tip`, `base`, `sell` item fields of `/api/inventory` (the bot's own text; `tipView` there stays the open A4 part); quest strip = `/api/quests` `words`; game feed = `/api/log` (`seq`, `since`) + `/api/alerts?since=` + SSE topics; minimap = `/api/senses`. Handshake = `contract` "1.2" on `/api/config`. Still open and not needed for slice one: per-quest `word` and `buttons[]` (A5), `tipView` on inventory items (A4), A9.
