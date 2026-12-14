#!/usr/bin/env python3
"""Serves the recorded replies of a real Proving Ground bot (ui/test/fixtures/*_real.json) as the watch API, for a window run
when no bot is alive. Same wire as the bot: GET /api/<route> JSON, /api/events SSE (hello, then change events), 404 for /stream
and /api/update/*, like the real bot. With --token T every /api request needs `Authorization: Bearer T` (else 401), so the
wrong-token banner can be tried.

POST verbs: without --scenario every POST answers 200 {"ok":true} (the Start verb). With --scenario ok|refuse (or env
UIREPLAY_SCENARIO) the verbs the app sends answer like the real handlers (internal/watch), statefully: merc revive, cancel and
claim (GET /api/merc), orders with the 402 charter (approve pays it), Repair now, the automation switches (GET /api/automation),
quests mode, auto, start, hand-in and pick, and the vault verbs over the recorded vault items. `ok` makes them work and move
state, `refuse` answers each with the bot's refusal words. --merc none|dead|alive picks the mercenary at the start (default
dead). Usage: replay.py FIXTURE_DIR PORT [--token T] [--scenario ok|refuse] [--merc none|dead|alive]"""
import http.server, json, os, socketserver, sys, time

FILES = {"config": "config_real", "hero": "hero_real", "glance": "glance_real", "uptime": "uptime_real", "quests": "quests_real",
         "alerts": "alerts_real", "vault": "vault_real", "journal": "journal_real", "characters": "characters_real",
         "codex": "codex_real", "commands": "commands_real", "history": "history_real", "loadout": "loadout_real",
         "hero/points": "points_real", "log": "log_now"}

MERC_DELAY = 4.0  # seconds a revive or a claim stays queued
REVIVE_PRICE, REVIVE_NEED, REPAIR_COST = 220, 330, 180
CHARTER = {"Dark Wood": 20, "Black Marsh": 40}  # areas above the hero and the tally a charter costs
AUTOMATIONS = [  # id, title, text, unlocked, unlock condition, have; ids from data/unlocks/automations.json, texts shortened
    ("auto_quests", "Quests by themselves", "The bot starts and finishes quests when it is safe.", True, "Kill Baal on Normal.", 3),
    ("auto_vault_tidy", "Tidy the vault", "The bot sorts the vault between runs.", True, "Kill Baal on Normal.", 3),
    ("auto_merc", "Mercenary care", "The bot revives and re-hires the mercenary.", True, "Kill Andariel.", 3),
    ("auto_equip", "Equip upgrades", "The bot wears better gear it finds.", False, "Kill Baal on Nightmare.", 1),
    ("auto_gamble", "Gamble for gear", "The bot spends spare gold at the gambler.", False, "Reach level 30 with 3 heroes.", 2)]
UNLOCKED = {a[0]: a[3] for a in AUTOMATIONS}
DEFAULT_SWITCH = {a[0]: a[0] != "auto_vault_tidy" for a in AUTOMATIONS}  # the default (no scenario) view: one earned switch is Off
NEXT_UNLOCK = {"schema": "watch.unlocks.next/1", "next": {"id": "vault_tab_2", "group": "vault", "tier": 2, "open": False,
               "title": "A second vault tab", "teaser": "Clear Act II on Normal with any hero.", "price": 400, "how": "Earn it, or pay 400 tally."}}


def automation_rows(switch):
    return {"automations": [{"id": i, "title": t, "text": x, "unlockText": c, "unlocked": u, "on": switch[i] and u,
                             "have": h, "need": 3, "active": u and switch[i], "scope": "hero" if u else ""}
                            for i, t, x, u, c, h in AUTOMATIONS]}


class Fx:
    """The state behind the POST verbs. handle() returns (status, body) for a POST or None when the path is not one of them."""

    def __init__(self, scenario, merc="dead", vault=None, quests=None, now=time.time):
        self.scenario, self.now = scenario, now
        self.refuse = scenario == "refuse"
        self.gold, self.stash, self.tally = 1240, 5300, 5 if self.refuse else 60
        self.merc, self.merc_req, self.merc_kind, self.merc_at = merc, None, "", 0.0
        self.broken, self.switch = True, {a[0]: True for a in AUTOMATIONS}
        self.orders, self.next_order = [], 1
        self.vault = vault or {"items": []}
        self.quests = quests if quests is not None else {}
        self.mode = self.quests.get("mode", "train")

    def settle(self):
        if self.merc_req == "queued" and self.now() - self.merc_at >= MERC_DELAY:
            self.merc_req, self.merc = "done", "alive"
            if self.merc_kind == "revive":
                self.gold -= REVIVE_PRICE

    @staticmethod
    def no(status, code, error):
        return status, {"ok": False, "code": code, "error": error}

    # GET views
    def merc_view(self):
        self.settle()
        v = {"schema": "watch.merc/1", "state": self.merc, "price": 0, "gold": self.gold, "need": 0,
             "button": {"action": "none", "label": "Revive mercenary", "enabled": False,
                        "reason": "no mercenary is hired" if self.merc == "none" else "the mercenary is alive"}}
        if self.merc == "dead":
            v["price"], v["need"] = REVIVE_PRICE, REVIVE_NEED
            b = v["button"]
            if self.merc_req == "queued":
                b.update(action="cancel", label="Cancel revive", enabled=True, reason="")
            elif self.gold < REVIVE_NEED and not self.refuse:
                b["reason"] = "need %d more gold" % (REVIVE_NEED - self.gold)
            else:
                b.update(action="request", enabled=True, reason="")
        if self.merc_req:
            v["request"] = {"state": self.merc_req, "at": int(self.merc_at)}
        return v

    def automation_view(self):
        return automation_rows(self.switch)

    def quests_view(self, base):
        return dict(base, mode=self.mode)

    # POST
    def handle(self, path, body):
        self.settle()
        if path.startswith("/api/merc/"):
            return self.post_merc(path[len("/api/merc/"):])
        if path == "/api/orders":
            return self.post_order(body)
        if path == "/api/orders/cancel":
            before = len(self.orders)
            self.orders = [o for o in self.orders if o["id"] != body.get("id")]
            return (200, {"ok": True}) if len(self.orders) < before else self.no(404, "not-found", "no such order")
        if path in ("/api/repair/request", "/api/repair"):
            return self.post_repair()
        if path == "/api/repair/cancel":
            return self.no(409, "none", "no repair is requested")
        if path == "/api/automation/switch":
            return self.post_switch(body)
        if path.startswith("/api/quests/"):
            return self.post_quest(path[len("/api/quests/"):].split("/"), body)
        if path.startswith("/api/vault/"):
            return self.post_vault(path[len("/api/vault/"):], body)
        return None

    def post_merc(self, verb):
        if verb == "revive":
            if self.merc != "dead":
                return self.no(409, "state", "the mercenary is alive")
            if self.merc_req == "queued":
                return self.no(409, "queued", "the bot is reviving him now")
            if self.refuse or self.gold < REVIVE_NEED:
                return self.no(409, "state", "need %d more gold" % max(REVIVE_NEED - self.gold, 1))
            self.merc_req, self.merc_kind, self.merc_at = "queued", "revive", self.now()
            return 200, {"ok": True, "request": {"state": "queued", "at": int(self.merc_at)}}
        if verb == "cancel":
            if self.merc_req != "queued" or self.merc_kind != "revive":
                return self.no(409, "none", "there is no waiting revive request")
            self.merc_req = "cancelled"
            return 200, {"ok": True, "request": None}
        if verb == "claim":
            if self.refuse or self.merc != "none":
                return self.no(409, "state", "the free Rogue is not on offer: Blood Raven is not dead on Normal, or a mercenary was already hired")
            self.merc_req, self.merc_kind, self.merc_at = "queued", "claim", self.now()
            return 200, {"ok": True, "request": {"state": "queued"}}
        return None

    def post_order(self, b):
        area, price = b.get("area", ""), CHARTER.get(b.get("area", ""), 0)
        if not b.get("kind") or not area:
            return self.no(400, "bad-order", "an order needs a kind and an area")
        charter = None
        if price and b["kind"] == "go":
            charter = {"area": area, "price": price, "text": "%s is meant for levels 10 to 14 and I am level 6. A charter costs %d tally." % (area, price)}
            if not b.get("approve"):
                return 402, {"ok": False, "code": "charter-needed", "error": "tally: this trip needs a charter: " + charter["text"], "charter": charter}
            if self.tally < price:
                return 402, {"ok": False, "code": "insufficient", "error": "currency: balance too low: a charter costs %d, you have %d" % (price, self.tally), "charter": charter}
        if self.refuse and not price:
            return self.no(409, "order-state", "watch: at most 5 open orders")
        if b.get("replace"):
            self.orders = []
        self.tally -= price
        o = {"id": self.next_order, "kind": b["kind"], "area": area, "minutes": b.get("minutes", 0), "state": "queued"}
        self.next_order += 1
        self.orders.append(o)
        return 200, dict({"ok": True, "order": o}, **({"charter": charter} if charter else {}))

    def post_repair(self):
        if self.refuse:
            return self.no(409, "pact", "a Pact forbids repairs")
        if not self.broken:
            return self.no(409, "undamaged", "nothing worn is damaged")
        self.broken, self.gold = False, self.gold - REPAIR_COST
        return 200, {"ok": True, "request": {"state": "done", "kind": "repair"}}

    def post_switch(self, b):
        i = b.get("id")
        if self.refuse or not UNLOCKED.get(i):
            return self.no(409, "locked", "this automation is still locked or unknown")
        self.switch[i] = bool(b.get("on"))
        return 200, dict({"ok": True}, **self.automation_view())

    def post_quest(self, parts, b):
        if parts == ["mode"]:
            if self.refuse:
                return 409, {"ok": False, "code": "paused", "reason": "The bot is paused; resume it before changing the mode."}
            self.mode = b.get("mode", self.mode)
            return 200, {"ok": True, "mode": self.mode, "reason": "Mode set to %s." % self.mode}
        if parts == ["away", "dismiss"]:
            return 200, {"ok": True}
        if len(parts) < 2:
            return self.no(404, "route", "no such quest route")
        q, verb = parts[0], "_".join(parts[1:])
        if self.refuse:
            words = {"start": ("not_ready", "%s is not ready: she would likely kill you. Train first." % q),
                     "handin": ("not_awaiting", "%s is not waiting for the hand-in." % q),
                     "auto": ("auto_never", "%s starts by itself while the quest board is on and the hero is ready; there is no switch for it." % q),
                     "choose": ("list_changed", "The list of items changed since you opened it; look at it again and choose.")}
            if verb in words:
                return 409, {"ok": False, "code": words[verb][0], "reason": words[verb][1], "quest": q}
        if verb == "choose" and not (b.get("confirm") and b.get("nonce") and b.get("item")):
            return 400, {"ok": False, "code": "confirm_needed", "reason": "Choosing is permanent and happens once; send confirm: true after the player confirmed."}
        done = {"start": "%s started.", "handin": "Handing in %s.", "auto": "Auto-start changed for %s.", "choose": "Applying the reward for %s.",
                "cancel": "%s stopped.", "try": "%s started.", "retry": "%s will try again."}
        pending = verb in ("handin", "choose")
        return (202 if pending else 200), {"ok": True, "pending": pending, "quest": q, "reason": done.get(verb, "%s: done.") % q}

    def post_vault(self, verb, b):
        items = self.vault.get("items", [])
        by_id = {i.get("id"): i for i in items}
        ids = b.get("ids") or []
        if verb not in ("sellquote", "sell", "equip", "discard", "pin", "unpin", "revealgold"):
            return None
        if not ids:
            return self.no(400, "ids", "send 1 to 200 ids")
        its = [by_id[i] for i in ids if i in by_id]
        if not its:
            return 409, {"ok": False, "done": [], "failed": [{"id": i, "code": "missing", "error": "no such item"} for i in ids]}
        it = its[0]
        value = int(it.get("value", 100))
        fail = lambda c, w: (409, {"ok": False, "done": [], "failed": [{"id": it["id"], "code": c, "error": w}]})
        if verb == "sellquote":
            q = {"asked": len(ids), "count": 0 if it.get("pin") else 1, "lines": [{"id": it["id"], "gold": value}], "total": value,
                 "stash": self.stash, "stashAfter": self.stash + value, "confirmAt": 2000, "needConfirm": value >= 2000}
            if it.get("pin"):
                q["reasons"] = [{"code": "pinned", "n": 1, "why": "pinned items are never sold"}]
            return 200, q
        refuse = {"sell": ("room", "no room in the stash"), "equip": ("class", "only a Paladin can use it"),
                  "discard": ("pinned", "pinned items cannot be discarded"), "revealgold": ("gold", "the stash holds %d gold; an identify costs 80" % self.stash),
                  "pin": ("pincap", "too many pinned items"), "unpin": ("state", "it is not pinned")}
        if self.refuse:
            return fail(*refuse[verb])
        if verb == "sell":
            if it.get("pin"):
                return fail("pinned", "vault: pinned items are never sold")
            items.remove(it)
            self.stash += value
            return 200, {"ok": True, "done": [it["id"]], "sale": {"id": "ui", "state": "done", "items": 1, "done": 1, "gold": value, "stashBefore": self.stash - value,
                         "stashAfter": self.stash, "line": "Sold 1 for %d gold. Stash: %d." % (value, self.stash)}}
        if verb == "equip":
            items.remove(it)
            return 200, {"ok": True, "done": [it["id"]], "equipped": [{"id": it["id"], "slot": "head", "where": "vault"}]}
        if verb == "discard":
            items.remove(it)
            return 200, {"ok": True, "done": [it["id"]]}
        if verb in ("pin", "unpin"):
            it["pin"] = verb == "pin"
            return 200, {"ok": True, "done": [it["id"]]}
        if self.stash < 80:  # revealgold
            return fail(*refuse["revealgold"])
        self.stash -= 80
        it["identified"] = True
        return 200, {"ok": True, "done": [it["id"]], "order": {"id": "ui", "state": "revealed", "total": 1, "want": 1, "done": 1, "paid": 80,
                     "stashAfter": self.stash, "line": "Identified 1 for 80 gold. Stash: %d." % self.stash}}


def load(d, name):
    with open(os.path.join(d, name + ".json"), "rb") as fh:
        return json.loads(fh.read())


def make_handler(D, PORT, TOKEN, fx):
    class H(http.server.BaseHTTPRequestHandler):
        protocol_version = "HTTP/1.1"

        def log_message(self, *a):
            pass

        def reply(self, code, body=b"{}"):
            if not isinstance(body, bytes):
                body = json.dumps(body).encode()
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def authed(self):
            return not TOKEN or self.headers.get("Authorization") == "Bearer " + TOKEN

        def do_POST(self):
            raw = self.rfile.read(int(self.headers.get("Content-Length") or 0))
            if not self.authed():
                return self.reply(401, b'{"ok":false,"code":"token","error":"unauthorized"}')
            if fx:
                try:
                    body = json.loads(raw or b"{}")
                except ValueError:
                    return self.reply(400, {"ok": False, "code": "body", "error": "body must be one small JSON object with known fields"})
                r = fx.handle(self.path.split("?")[0], body if isinstance(body, dict) else {})
                if r:
                    return self.reply(*r)
            self.reply(200, b'{"ok":true,"reason":"replayed","state":"accepted"}')

        def do_GET(self):
            path = self.path.split("?")[0]
            if not path.startswith("/api/"):
                return self.reply(404, b'{"ok":false,"code":"route"}')
            if not self.authed():
                return self.reply(401, b'{"ok":false,"code":"auth"}')
            route = path[5:]
            if route == "events":
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.send_header("Cache-Control", "no-store")
                self.end_headers()
                try:
                    self.wfile.write(b'retry: 2000\nid: 0\nevent: hello\ndata: {"schema":"watch.event/1","seq":0}\n\n')
                    self.wfile.flush()
                    seq = 0
                    while True:
                        time.sleep(5)
                        seq += 1
                        self.wfile.write(('id: %d\nevent: change\ndata: {"schema":"watch.event/1","seq":%d}\n\n' % (seq, seq)).encode())
                        self.wfile.flush()
                except OSError:
                    return
            if fx and route == "unlocks/next":
                return self.reply(200, NEXT_UNLOCK)
            if fx and route == "merc":
                return self.reply(200, fx.merc_view())
            if fx and route == "automation":
                return self.reply(200, fx.automation_view())
            if route in ("automation", "unlocks/next"):  # the Unlocks panel, in the default mode too (a page with a Referer keeps the picture)
                if self.headers.get("Referer"):
                    return self.reply(404, b'{"ok":false,"code":"route"}')
                return self.reply(200, automation_rows(DEFAULT_SWITCH) if route == "automation" else NEXT_UNLOCK)
            f = FILES.get(route)
            if not f:
                return self.reply(404, b'{"ok":false,"code":"route"}')
            body = load(D, f)
            if route == "config":  # the recorded answer port belongs to the dead bot: answer on this port instead
                body["answerPort"] = PORT
            if fx and route == "vault":
                body = dict(body, items=fx.vault["items"], total=len(fx.vault["items"]))
            if fx and route == "quests":
                body = fx.quests_view(body)
            self.reply(200, body)

    return H


class S(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True


def main(argv):
    D, PORT = argv[1], int(argv[2])
    opt = lambda k, env="": argv[argv.index(k) + 1] if k in argv else os.environ.get(env, "")
    TOKEN, scenario, merc = opt("--token"), opt("--scenario", "UIREPLAY_SCENARIO"), opt("--merc", "UIREPLAY_MERC") or "dead"
    if scenario not in ("", "ok", "refuse") or merc not in ("none", "dead", "alive"):
        sys.exit("replay.py: --scenario is ok or refuse, --merc is none, dead or alive")
    fx = None
    if scenario:
        vault = load(D, "vault_real")
        if not vault.get("items"):  # the recorded vault is empty: give the verbs something to act on (V ui/test/fixtures/vault_grid.json)
            grid = load(D, "vault_grid")
            vault = dict(vault, exists=True, hero=grid.get("hero", "Sorc"), items=grid["items"], total=len(grid["items"]))
        fx = Fx(scenario, merc, vault, load(D, "quests_real"))
    S(("127.0.0.1", PORT), make_handler(D, PORT, TOKEN, fx)).serve_forever()


if __name__ == "__main__":
    main(sys.argv)
