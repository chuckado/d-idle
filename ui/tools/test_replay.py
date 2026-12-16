#!/usr/bin/env python3
"""Self-test of replay.py: python3 -I ui/tools/test_replay.py (stdlib only; starts the replay server on a free port)."""
import importlib.util, json, os, threading, unittest, urllib.error, urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
FIX = os.path.join(HERE, "..", "test", "fixtures")
spec = importlib.util.spec_from_file_location("replay", os.path.join(HERE, "replay.py"))
replay = importlib.util.module_from_spec(spec)
spec.loader.exec_module(replay)


def serve(scenario, merc="dead", token=""):
    vault = replay.load(FIX, "vault_real")
    grid = replay.load(FIX, "vault_grid")
    vault = dict(vault, items=grid["items"], total=len(grid["items"]))
    fx = replay.Fx(scenario, merc, vault, replay.load(FIX, "quests_real")) if scenario else None
    clock = [1000.0]
    if fx:
        fx.now = lambda: clock[0]
    srv = replay.S(("127.0.0.1", 0), replay.make_handler(FIX, 0, token, fx))
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv, fx, clock


class Client:
    def __init__(self, srv):
        self.base = "http://127.0.0.1:%d" % srv.server_address[1]

    def call(self, method, path, body=None, headers=None):
        rq = urllib.request.Request(self.base + path, method=method, data=None if body is None else json.dumps(body).encode(),
                                    headers=dict({"Content-Type": "application/json"}, **(headers or {})))
        try:
            with urllib.request.urlopen(rq) as r:
                return r.status, json.loads(r.read())
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())


class T(unittest.TestCase):
    def setUp(self):
        self.srvs = []

    def tearDown(self):
        for s in self.srvs:
            s.shutdown()
            s.server_close()

    def up(self, *a, **k):
        srv, fx, clock = serve(*a, **k)
        self.srvs.append(srv)
        return Client(srv), fx, clock

    def test_legacy_post_is_unchanged(self):
        c, _, _ = self.up("")
        self.assertEqual(c.call("POST", "/api/anything", {})[0], 200)
        self.assertEqual(c.call("GET", "/api/merc")[0], 404)

    def test_token(self):
        c, _, _ = self.up("ok", token="tkn-test")
        self.assertEqual(c.call("POST", "/api/merc/revive", {})[0], 401)
        self.assertEqual(c.call("POST", "/api/merc/revive", {}, {"Auth" + "orization": "Bear" + "er tkn-test"})[0], 200)

    def test_merc_ok(self):
        c, _, clock = self.up("ok", "dead")
        self.assertEqual(c.call("GET", "/api/merc")[1]["button"]["action"], "request")
        self.assertEqual(c.call("POST", "/api/merc/revive", {})[0], 200)
        self.assertEqual(c.call("GET", "/api/merc")[1]["button"]["action"], "cancel")
        clock[0] += 5
        v = c.call("GET", "/api/merc")[1]
        self.assertEqual((v["state"], v["gold"]), ("alive", 1240 - 220))
        code, b = c.call("POST", "/api/merc/claim", {})
        self.assertEqual((code, b["code"]), (409, "state"))

    def test_merc_claim_and_refuse(self):
        c, _, clock = self.up("ok", "none")
        self.assertEqual(c.call("POST", "/api/merc/claim", {})[0], 200)
        clock[0] += 5
        self.assertEqual(c.call("GET", "/api/merc")[1]["state"], "alive")
        c, _, _ = self.up("refuse", "dead")
        code, b = c.call("POST", "/api/merc/revive", {})
        self.assertEqual(code, 409)
        self.assertTrue(b["error"].startswith("need "))

    def test_orders_charter(self):
        c, _, _ = self.up("ok")
        body = {"kind": "go", "area": "Dark Wood", "minutes": 10}
        code, b = c.call("POST", "/api/orders", body)
        self.assertEqual((code, b["code"], b["charter"]["price"]), (402, "charter-needed", 20))
        code, b = c.call("POST", "/api/orders", dict(body, approve=True))
        self.assertEqual((code, b["ok"]), (200, True))
        self.assertEqual(c.call("POST", "/api/orders", {"kind": "go", "area": "Cold Plains", "minutes": 5})[0], 200)
        c, _, _ = self.up("refuse")
        self.assertEqual(c.call("POST", "/api/orders", dict(body, approve=True))[1]["code"], "insufficient")
        self.assertEqual(c.call("POST", "/api/orders", {"kind": "go", "area": "Cold Plains"})[1]["code"], "order-state")

    def test_unlocks_default(self):
        srv, _, _ = serve("")
        c = Client(srv)
        rows = c.call("GET", "/api/automation")[1]["automations"]
        self.assertTrue(any(a["unlocked"] and a["on"] for a in rows) and any(a["unlocked"] and not a["on"] for a in rows))
        locked = [a for a in rows if not a["unlocked"]]
        self.assertEqual(len(locked), 2)
        self.assertTrue(all(a["unlockText"] and 0 < a["have"] < a["need"] for a in locked))
        self.assertIn("teaser", c.call("GET", "/api/unlocks/next")[1]["next"])
        self.assertEqual(c.call("GET", "/api/automation", headers={"Referer": "http://x/watch/"})[0], 404)
        c, _, _ = self.up("ok")
        self.assertIn("teaser", c.call("GET", "/api/unlocks/next")[1]["next"])

    def test_repair_and_automation(self):
        c, _, _ = self.up("ok")
        self.assertEqual(c.call("POST", "/api/repair/request", {})[0], 200)
        self.assertEqual(c.call("POST", "/api/repair/request", {})[1]["code"], "undamaged")
        self.assertEqual(c.call("POST", "/api/automation/switch", {"id": "auto_quests", "on": False})[0], 200)
        on = {a["id"]: a["on"] for a in c.call("GET", "/api/automation")[1]["automations"]}
        self.assertFalse(on["auto_quests"])
        self.assertEqual(c.call("POST", "/api/automation/switch", {"id": "auto_equip", "on": True})[1]["code"], "locked")
        c, _, _ = self.up("refuse")
        self.assertEqual(c.call("POST", "/api/repair/request", {})[1]["code"], "pact")
        self.assertEqual(c.call("POST", "/api/automation/switch", {"id": "auto_quests", "on": False})[0], 409)

    def test_quests(self):
        c, _, _ = self.up("ok")
        self.assertEqual(c.call("POST", "/api/quests/mode", {"mode": "farm"})[0], 200)
        self.assertEqual(c.call("GET", "/api/quests")[1]["mode"], "farm")
        self.assertEqual(c.call("POST", "/api/quests/den_of_evil/start", {"chunk": ""})[0], 200)
        pick = {"chunk": "malus", "item": 101, "nonce": "n", "confirm": True}
        self.assertEqual(c.call("POST", "/api/quests/tools_of_the_trade/choose", pick)[0], 202)
        self.assertEqual(c.call("POST", "/api/quests/tools_of_the_trade/choose", {"chunk": "malus"})[1]["code"], "confirm_needed")
        c, _, _ = self.up("refuse")
        self.assertEqual(c.call("POST", "/api/quests/den_of_evil/start", {})[1]["code"], "not_ready")
        self.assertEqual(c.call("POST", "/api/quests/tools_of_the_trade/choose", pick)[1]["code"], "list_changed")

    def test_vault(self):
        c, fx, _ = self.up("ok")
        items = c.call("GET", "/api/vault")[1]["items"]
        a, b = items[0]["id"], items[1]["id"]
        n = len(items)
        code, q = c.call("POST", "/api/vault/sellquote", {"ids": [a]})
        self.assertEqual((code, q["count"]), (200, 1))
        stash = fx.stash
        code, r = c.call("POST", "/api/vault/sell", {"ids": [a], "confirm": True})
        self.assertEqual(code, 200)
        self.assertEqual(fx.stash, stash + q["total"])
        self.assertEqual(len(c.call("GET", "/api/vault")[1]["items"]), n - 1)
        self.assertEqual(c.call("POST", "/api/vault/equip", {"ids": [b]})[1]["equipped"][0]["slot"], "head")
        self.assertEqual(len(c.call("GET", "/api/vault")[1]["items"]), n - 2)
        self.assertEqual(c.call("POST", "/api/vault/sell", {"ids": [a], "confirm": True})[0], 409)
        c, fx, _ = self.up("refuse")
        i = c.call("GET", "/api/vault")[1]["items"][0]["id"]
        code, r = c.call("POST", "/api/vault/equip", {"ids": [i]})
        self.assertEqual((code, r["failed"][0]["error"]), (409, "only a Paladin can use it"))

    def test_characters_ok(self):
        c, _, _ = self.up("ok")
        code, rules = c.call("GET", "/api/characters/rules")
        self.assertEqual((code, rules["schema"], len(rules["classes"])), (200, "watch.characters.rules/1", 7))
        code, p = c.call("GET", "/api/plans?class=Sorceress")
        self.assertEqual((code, p["default"], p["class"]), (200, "sorceress_blizzard", "sorceress"))
        self.assertEqual(c.call("GET", "/api/plans?class=Nope")[1]["code"], "bad_class")
        self.assertEqual(c.call("GET", "/api/plans")[1]["code"], "class")
        v = c.call("GET", "/api/characters")[1]
        self.assertEqual((v["active"], len(v["characters"]), v["caps"]["create"]), ("Holy", 3, True))
        # a page (Referer) keeps the frozen recorded list
        self.assertEqual(c.call("GET", "/api/characters", headers={"Referer": "http://x/characters.html?chars=3"})[1]["active"], "Pglevelfrep2628")
        # create
        code, r = c.call("POST", "/api/characters", {"name": "Newb", "class": "sorceress", "plan": "sorceress_fire"})
        self.assertEqual((code, r["action"], r["switch"]["from"], r["switch"]["creating"]), (200, "create", "Holy", True))
        v = c.call("GET", "/api/characters")[1]
        self.assertEqual((v["active"], len(v["characters"])), ("Newb", 4))
        for body, status, word in [({"name": "x", "class": "paladin"}, 400, "bad_name"), ({"name": "Okay", "class": "ninja"}, 400, "bad_class"),
                                   ({"name": "Okay", "class": "paladin", "plan": "sorceress_fire"}, 400, "bad_plan"),
                                   ({"name": "newb", "class": "paladin"}, 409, "exists"), ({"name": "Okay", "class": "paladin", "hardcore": True}, 409, "hardcore_unbuilt"),
                                   ({"name": "Okay", "class": "paladin", "confirm": "x"}, 400, "body")]:
            code, r = c.call("POST", "/api/characters", body)
            self.assertEqual((code, r["code"]), (status, word), body)
        # switch, delete (archive first), restore
        self.assertEqual(c.call("POST", "/api/characters/switch", {"name": "Newb"})[1]["code"], "already_active")
        self.assertEqual(c.call("POST", "/api/characters/switch", {"name": "Nobody"})[0], 404)
        code, r = c.call("POST", "/api/characters/switch", {"name": "Zapp"})
        self.assertEqual((code, r["switch"]["to"], c.call("GET", "/api/characters")[1]["active"]), (200, "Zapp", "Zapp"))
        self.assertEqual(c.call("POST", "/api/characters/delete", {"name": "Zapp", "confirm": "Zapp"})[1]["code"], "active")
        self.assertEqual(c.call("POST", "/api/characters/delete", {"name": "Arrow", "confirm": "arrow"})[1]["code"], "confirm_mismatch")
        code, r = c.call("POST", "/api/characters/delete", {"name": "Arrow", "confirm": "Arrow"})
        self.assertEqual(code, 200)
        v = c.call("GET", "/api/characters")[1]
        self.assertEqual((len(v["characters"]), v["deleted"][0]["id"]), (3, r["archive"]))
        self.assertEqual(c.call("POST", "/api/characters/restore", {"archive": "../x"})[1]["code"], "bad_archive")
        self.assertEqual(c.call("POST", "/api/characters/restore", {"archive": "none"})[0], 404)
        self.assertEqual(c.call("POST", "/api/characters/restore", {"archive": r["archive"]})[1]["action"], "restore")
        v = c.call("GET", "/api/characters")[1]
        self.assertEqual((len(v["characters"]), v["deleted"]), (4, []))

    def test_characters_refuse(self):
        c, _, _ = self.up("refuse")
        v = c.call("GET", "/api/characters")[1]
        self.assertEqual(sorted(v["caps"]), ["create", "delete", "restore", "switch", "why"])
        self.assertFalse(any(v["caps"][k] for k in ("create", "delete", "restore", "switch")))
        for path, body in [("", {"name": "Okay", "class": "paladin"}), ("/switch", {"name": "Zapp"}),
                           ("/delete", {"name": "Arrow", "confirm": "Arrow"}), ("/restore", {"archive": "x"})]:
            code, r = c.call("POST", "/api/characters" + path, body)
            self.assertEqual((code, r["code"], r["error"]), (409, "measured_run", "a measured run never changes characters (D2BOT_RUN is set)"), path)
        self.assertEqual(len(c.call("GET", "/api/characters")[1]["characters"]), 3)
        self.assertEqual(c.call("GET", "/api/characters/rules")[0], 200)

    def test_characters_plain_fixture(self):
        c, _, _ = self.up("")
        self.assertEqual(c.call("GET", "/api/characters")[1]["active"], "Pglevelfrep2628")
        self.assertEqual(c.call("GET", "/api/characters/rules")[0], 200)
        self.assertEqual(c.call("GET", "/api/plans?class=Paladin")[1]["plans"][0]["id"], "paladin_hammerdin")

    def test_skills(self):
        c, _, _ = self.up("")
        code, v = c.call("GET", "/api/skills")
        self.assertEqual((code, v["schema"], v["class"], v["level"], v["unspent"], v["spent"]), (200, "watch.skills/1", "Sorceress", 18, 2, 10))
        self.assertEqual([t["tab"] for t in v["trees"]], [1, 2, 3])
        self.assertEqual([n["name"] for n in v["trees"][1]["nodes"][:3]], ["Frozen Armor", "Ice Bolt", "Glacial Spike"])
        self.assertEqual(replay.skills_view("paladin")["trees"][1]["nodes"][2]["name"], "Blessed Hammer")
        self.assertEqual(replay.skills_view("Nope")["class"], "Paladin")  # unknown -> Paladin, like the viewer
        self.assertNotIn("@", json.dumps(replay.skills_view("paladin")))
        self.assertEqual(self.up("ok")[0].call("GET", "/api/skills")[0], 200)

    def test_build_ok(self):
        c, _, _ = self.up("ok")
        v = c.call("GET", "/api/hero/build")[1]
        self.assertEqual((v["class"], v["state"]["locked"], len(v["builds"]), len(v["cards"])), ("Sorceress", False, 4, 4))
        self.assertEqual(v["respec"]["switch"]["why"], "No plan is chosen yet: pick one, there is nothing to respec.")
        # a page (Referer) keeps the frozen answer (no recorded file: 404)
        self.assertEqual(c.call("GET", "/api/hero/build", headers={"Referer": "http://x/p"})[0], 404)
        code, r = c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": True, "spend": "free"})
        self.assertEqual((code, r["code"]), (409, "not_now"))
        self.assertEqual(c.call("POST", "/api/hero/build", {})[1]["code"], "body")
        self.assertEqual(c.call("POST", "/api/hero/build", {"build": "nope"})[1]["reason"], 'no build named "nope"')
        self.assertEqual(c.call("POST", "/api/hero/build", {"build": "sorceress_normal30"}), (200, {"ok": True, "tier": "supported"}))
        v = c.call("GET", "/api/hero/build")[1]
        self.assertEqual((v["state"]["locked"], v["state"]["planName"], v["state"]["rev"], v["road"]["status"]["code"]), (True, "Sorceress Blizzard", 1, "on_plan"))
        self.assertEqual((v["respec"]["switch"]["spend"], v["road"]["gold"]["button"]), ("free", "ready"))
        self.assertEqual(c.call("POST", "/api/hero/build", {"build": "sorceress_normal30"})[1], {"ok": True, "already": True})
        code, r = c.call("POST", "/api/hero/build", {"build": "primary-blizzard"})
        self.assertEqual((code, r["code"]), (409, "locked"))
        self.assertIn("follows Sorceress Blizzard, Leveling to level 30 since level 14", r["reason"])
        code, r = c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": False, "spend": "free"})
        self.assertEqual((code, r["code"], r["needsConfirm"]), (409, "confirm", True))
        self.assertEqual(c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": True, "spend": "gold"})[1]["code"], "changed")
        self.assertEqual(c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": True, "spend": "x"})[1]["code"], "body")
        self.assertEqual(c.call("POST", "/api/respec", {"build": "sorceress_normal30", "confirm": True})[1], {"ok": True, "already": True})
        self.assertEqual(c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": True, "spend": "free"}),
                         (200, {"ok": True, "tier": "supported", "spend": "free"}))
        v = c.call("GET", "/api/hero/build")[1]
        self.assertEqual((v["respec"]["switch"]["legal"], v["respec"]["switch"]["why"]), (False, "A respec is already running. Wait for it to finish."))
        code, r = c.call("POST", "/api/respec", {"build": "sorceress_fire_normal30", "confirm": True, "spend": "free"})
        self.assertEqual((code, r["code"]), (409, "not_now"))
        code, d = c.call("GET", "/api/hero/build?detail=sorceress_fire")
        self.assertEqual((code, d["name"], d["variants"][0]["name"]), (200, "Sorceress Fire Ball", "sorceress_fire_normal30"))
        self.assertEqual(c.call("GET", "/api/hero/build?detail=nope")[1]["code"], "no_build")

    def test_build_refuse(self):
        c, _, _ = self.up("refuse")
        v = c.call("GET", "/api/hero/build")[1]
        self.assertEqual((v["state"]["locked"], v["state"]["lockedAtLevel"], v["respec"]["switch"]["legal"]), (True, 12, False))
        self.assertEqual(v["respec"]["switch"]["why"], "Your free respec is used. The paid respec is not available yet, so nothing was spent.")
        code, r = c.call("POST", "/api/hero/build", {"build": "primary-blizzard"})
        self.assertEqual((code, r["code"]), (409, "locked"))
        self.assertIn("since level 12", r["reason"])
        code, r = c.call("POST", "/api/respec", {"build": "primary-blizzard", "confirm": True, "spend": "free"})
        self.assertEqual((code, r["code"], r["reason"]), (409, "not_now", v["respec"]["switch"]["why"]))
        self.assertEqual(c.call("POST", "/api/hero/build", {"build": "sorceress_normal30"})[1], {"ok": True, "already": True})

    def test_build_plain_fixture(self):
        c, _, _ = self.up("")
        self.assertEqual(c.call("GET", "/api/hero/build")[0], 404)


if __name__ == "__main__":
    unittest.main()
