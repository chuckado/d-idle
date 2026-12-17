#!/usr/bin/env python3
"""Serves the recorded replies of a real Proving Ground bot (ui/test/fixtures/*_real.json) as the watch API, for a window run
when no bot is alive. Same wire as the bot: GET /api/<route> JSON, /api/events SSE (hello, then change events), 404 for /stream
and /api/update/*, like the real bot. With --token T every /api request needs `Authorization: Bearer T` (else 401), so the
wrong-token banner can be tried.

POST verbs: without --scenario every POST answers 200 {"ok":true} (the Start verb). With --scenario ok|refuse (or env
UIREPLAY_SCENARIO) the verbs the app sends answer like the real handlers (internal/watch), statefully: merc revive, cancel and
claim (GET /api/merc), orders with the 402 charter (approve pays it), Repair now, the automation switches (GET /api/automation),
quests mode, auto, start, hand-in and pick, the vault verbs over the recorded vault items, and the Characters verbs (POST
/api/characters create, /switch, /delete, /restore; the list GET /api/characters without a Referer is the stateful desk), and the Build verbs
(POST /api/hero/build choose, POST /api/respec; GET /api/hero/build[?detail=<card id>] without a Referer is the stateful desk). `ok` makes them work and move
state, `refuse` answers each with the bot's refusal words. --merc none|dead|alive picks the mercenary at the start (default
dead). GET /api/characters/rules and GET /api/plans?class=<class name> answer in every mode, and so does GET /api/skills (the Skills page, three trees; --class picks the hero). Usage: replay.py FIXTURE_DIR PORT [--token T] [--scenario ok|refuse] [--merc none|dead|alive] [--class sorceress|paladin]"""
import http.server, json, os, socketserver, sys, time, urllib.parse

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

# ---- the Characters desk (mirrors tools/uishots/fixtures_chars.go, card uishotschar; rules and refusal words of internal/charsel) ----
CLASSES = [("amazon", "Amazon"), ("sorceress", "Sorceress"), ("necromancer", "Necromancer"), ("paladin", "Paladin"),  # V charsel.Rules() golden
           ("barbarian", "Barbarian"), ("druid", "Druid"), ("assassin", "Assassin")]
RULES = {"schema": "watch.characters.rules/1", "classes": [{"id": i, "name": n} for i, n in CLASSES],
         "name": {"min": 2, "max": 15, "separators": "-_", "foldCase": True}, "hardcore": False}
CHARS_MEASURED = "a measured run never changes characters (D2BOT_RUN is set)"
CHARS_WHY = "a measured run is in progress (D2BOT_RUN)"
# class id -> vetted plans (id, name, shortName, identity, playStyle) and the community orders (id, buildId, name, description).
# V: ids and words read from GET /api/plans of `go run ./tools/uishots serve` (the real handler); the facts block is a short stand-in (U).
PLANS = {
    "sorceress": ([("sorceress_blizzard", "Sorceress Blizzard", "Blizzard", "Teleporting cold caster.", "Builds toward ice storms from afar and teleporting between packs."),
                   ("sorceress_fire", "Sorceress Fire Ball", "Fire Ball", "Fire caster, simple and strong early.", "Hurls balls of fire from a safe distance."),
                   ("sorceress_lightning", "Sorceress Lightning", "Lightning", "Chain Lightning caster.", "Sends lightning through whole packs from range.")],
                  [("sololeveling_sorceress_start", "sololeveling_sorceress", "Opening order, Charged Bolt and Nova", "Tested once: 0 of 8 boss kills at level 18. Weak with our attack rotation.")]),
    "amazon": ([("amazon_bow", "Amazon Bow", "Bow", "Exploding Arrow then Multishot archer.", "Shoots arrows from a distance."),
                ("amazon_javelin", "Amazon Javelin", "Javelin", "Poison Javelin and Lightning Fury thrower.", "Throws javelins from a short distance.")],
               [("sololeveling_amazon_start", "sololeveling_amazon", "Opening order, Fire and Exploding Arrow", "Fire Arrow first, then Exploding Arrow. Unproven: not measured in a real run.")]),
    "paladin": ([("paladin_hammerdin", "Paladin Hammerdin", "Hammerdin", "The magic-hammer Paladin.", "Fights up close with hammers that circle the hero."),
                 ("paladin_zeal_start", "Paladin Zeal start", "Zeal start", "Melee Paladin that holds Zeal with cheap auras.", "Fights in melee and keeps swinging.")],
                [("sololeveling_paladin_start", "sololeveling_paladin", "Opening order, Holy Fire and Zeal", "Tested once: 8 of 8 boss kills at level 18 with set-up gear. Direction only.")]),
    "necromancer": ([("necromancer_summoner", "Necromancer Summoner", "Summoner", "Army caster with skeletons and mages.", "Lets raised skeletons and mages do the fighting."),
                     ("necromancer_bone", "Necromancer Bone and Corpse Explosion", "Bone and Corpse Explosion", "Ranged bone caster.", "Throws bone spears and blows up corpses."),
                     ("necromancer_poison_nova", "Necromancer Poison Nova", "Poison Nova", "Poison caster, no aim needed.", "Builds toward a spreading poison cloud around the hero.")],
                    [("sololeveling_necromancer_start", "sololeveling_necromancer", "Opening order, Teeth then Bone Spear", "Tested once: 0 of 8 boss kills at level 18, like every necromancer plan tested.")]),
    "barbarian": ([("barbarian_frenzy", "Barbarian Frenzy", "Frenzy", "Tanky melee fighter with Frenzy.", "Charges in and swings fast, taking hits."),
                   ("barbarian_warcry", "Barbarian War Cry", "War Cry", "Endgame stun and area damage.", "Stuns nearby enemies and hits the whole area.")],
                  [("sololeveling_barbarian_start", "sololeveling_barbarian", "Opening order, Double Swing and Bash", "Mace Mastery, Bash, Double Swing. Unproven: not measured in a real run.")]),
    "druid": ([("druid_fire", "Druid Fire", "Fire", "Fissure, Firestorm and Molten Boulder.", "Calls fire up from the ground and rolls boulders."),
               ("druid_tornado", "Druid Tornado", "Tornado", "Endgame tornado caster.", "Spins tornadoes through packs from range.")],
              [("sololeveling_druid_start", "sololeveling_druid", "Opening order, Firestorm and Fissure", "Firestorm, Molten Boulder, Fissure. Unproven: not measured in a real run.")]),
    "assassin": ([("assassin_traps", "Assassin Traps", "Traps", "Trap layer with Wake of Fire and sentries.", "Lays traps and lets them do the damage.")],
                 [("sololeveling_assassin_start", "sololeveling_assassin", "Opening order, Fire Blast and Burst of Speed", "Fire Blast, Burst of Speed, Wake of Fire. Unproven: not measured in a real run.")]),
}
BODY_FIELDS = {"/api/characters": {"name", "class", "plan", "hardcore"}, "/api/characters/switch": {"name"},
               "/api/characters/delete": {"name", "confirm"}, "/api/characters/restore": {"archive"}}


def class_by_id(s):
    """charsel.ClassByID: id or display name, any case; an unknown class is an error that names it (no fallback class)."""
    for i, n in CLASSES:
        if s.lower() in (i, n.lower()):
            return i, n
    return None


def valid_name(n):
    """charsel.ValidName: 2 to 15 ASCII letters, at most one - or _, never first or last. Returns the error words or None."""
    if not 2 <= len(n) <= 15:
        return "a character name has 2 to 15 characters"
    sep = 0
    for k, c in enumerate(n):
        if c.isascii() and c.isalpha():
            continue
        if c in "-_":
            sep += 1
            if sep > 1 or k == 0 or k == len(n) - 1:
                return "a name may hold one hyphen or underscore, not at its start or end"
        else:
            return "a character name holds letters, and one hyphen or underscore at most"
    return None


def plans_view(cls):
    """GET /api/plans?class=: the shape of watch.PlansHandler. The facts block is a short stand-in (U), ids and words are the real ones."""
    ci = class_by_id(cls)
    if cls == "":
        return 400, {"ok": False, "code": "class", "error": "send ?class=<class name>"}
    if not ci:
        return 400, {"ok": False, "code": "bad_class", "error": "there is no class named " + cls}
    vetted, community = PLANS[ci[0]]

    def facts(short, sentence, plays):
        return {"shortName": short, "sentence": sentence, "playsLike": plays, "fromLevel": 1, "toLevel": 30, "respecs": [],
                "youWillSee": [{"clvl": 12, "text": "Around level 12 the hero is " + plays[0].lower() + plays[1:]}], "proof": {"state": "untested", "text": ""}}
    plans = [{"id": i, "name": n, "shortName": s, "class": ci[0], "group": "vetted", "default": k == 0, "identity": idt, "playStyle": ps, "proof": "",
              "facts": facts(s, idt, ps)} for k, (i, n, s, idt, ps) in enumerate(vetted)]
    orders = [{"id": i, "buildId": b, "name": n, "description": d, "group": "community",
               "facts": facts("Community orders (experimental)", "A community skill order.", "A community skill order; how it plays depends on the order.")}
              for i, b, n, d in community]
    return 200, {"schema": "watch.setup.plans/1", "class": ci[0], "default": plans[0]["id"] if plans else "", "plans": plans, "community": orders}


def rfc3339(t):
    return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime(t))


class CharsDesk:
    """The stateful Characters desk (-scenario ok / refuse). Same checks and words as the Go fixture; a switch or create takes
    effect at once (there is no engine to restart). Under refuse every verb answers 409 measured_run first."""

    def __init__(self, scenario, now=time.time):
        self.refuse, self.now, self.seq = scenario == "refuse", now, 0
        t = now()
        self.heroes = [{"name": "Holy", "class": "paladin", "level": 24, "played": t - 300},
                       {"name": "Zapp", "class": "sorceress", "level": 9, "played": t - 3 * 3600},
                       {"name": "Arrow", "class": "amazon", "level": 31, "played": t - 26 * 3600}]
        self.deleted, self.active = [], "Holy"

    def find(self, name):
        return next((k for k, h in enumerate(self.heroes) if h["name"].lower() == name.lower()), -1)

    def view(self):
        caps = {"create": True, "switch": True, "delete": True, "restore": True}
        if self.refuse:
            caps = {"create": False, "switch": False, "delete": False, "restore": False, "why": CHARS_WHY}
        chars = [{"name": h["name"], "class": h["class"], "className": dict(CLASSES)[h["class"]], "level": h["level"], "hardcore": False,
                  "expansion": True, "lastPlayed": rfc3339(h["played"]), "active": h["name"] == self.active, "archived": []} for h in self.heroes]
        return {"schema": "watch.characters/1", "active": self.active, "caps": caps, "characters": chars, "deleted": self.deleted}

    def result(self, action, name, archive="", frm=None, creating=False):
        r = {"schema": "watch.characters.result/1", "action": action, "name": name}
        if archive:
            r["archive"] = archive
        if frm is not None:
            r["switch"] = dict({"from": frm, "to": name}, **({"creating": True} if creating else {}), since=rfc3339(self.now()))
        return 200, r

    @staticmethod
    def no(status, code, error):
        return status, {"ok": False, "code": code, "error": error}

    def post(self, path, b):
        if set(b) - BODY_FIELDS[path] - {"hardcore"} or (path != "/api/characters" and b.get("hardcore")):  # a field of another verb is a mistake
            return self.no(400, "body", "unexpected field for this route")  # U: the words are the real handler's, the check is simplified
        if self.refuse:
            return self.no(409, "measured_run", CHARS_MEASURED)
        s = lambda k: b.get(k) if isinstance(b.get(k), str) else ""
        self.hardcore = bool(b.get("hardcore"))
        return {"/api/characters": self.create, "/api/characters/switch": self.switch, "/api/characters/delete": self.delete,
                "/api/characters/restore": self.restore}[path](s)

    def create(self, s):
        name, cls, plan = s("name"), s("class"), s("plan")
        if self.hardcore:
            return self.no(409, "hardcore_unbuilt", "hardcore characters are not built yet")
        e = valid_name(name)
        if e:
            return self.no(400, "bad_name", e)
        ci = class_by_id(cls)
        if not ci:
            return self.no(400, "bad_class", 'charsel: unknown class "%s"' % cls)
        if plan:
            owner = next((c for c, (v, _) in PLANS.items() for p in v if p[0] == plan), None)
            if not owner:
                return self.no(400, "bad_plan", "there is no plan named " + plan)
            if owner != ci[0]:
                pn = next(p[1] for p in PLANS[owner][0] if p[0] == plan)
                return self.no(400, "bad_plan", "the plan %s is for the %s, not the %s" % (pn, owner, ci[1]))
        if self.find(name) >= 0:
            return self.no(409, "exists", "a character named %s exists (names are not case sensitive)" % name)
        frm = self.active
        self.heroes.append({"name": name, "class": ci[0], "level": 1, "played": self.now()})
        self.active = name
        return self.result("create", name, frm=frm, creating=True)

    def switch(self, s):
        k = self.find(s("name"))
        if k < 0:
            return self.no(404, "not_found", "no character named " + s("name"))
        h = self.heroes[k]
        if h["name"] == self.active:
            return self.no(409, "already_active", h["name"] + " is already playing")
        frm = self.active
        h["played"], self.active = self.now(), h["name"]
        return self.result("switch", h["name"], frm=frm)

    def delete(self, s):
        name = s("name")
        if s("confirm") != name:
            return self.no(400, "confirm_mismatch", "type the exact name of the character to delete it")
        k = self.find(name)
        if k < 0:
            return self.no(404, "not_found", "no character named " + name)
        h = self.heroes[k]
        if h["name"] == self.active:
            return self.no(409, "active", h["name"] + " is playing: switch to another character first")
        self.seq += 1
        ref = {"id": "%s@20261216T120000%02d" % (h["name"], self.seq), "name": h["name"], "class": h["class"], "level": h["level"], "archivedAt": rfc3339(self.now())}
        del self.heroes[k]
        self.deleted.insert(0, ref)
        return self.result("delete", h["name"], archive=ref["id"])

    def restore(self, s):
        arch = s("archive")
        if "/" in arch or "\\" in arch or arch.startswith("."):
            return self.no(400, "bad_archive", "bad archive id")
        for k, a in enumerate(self.deleted):
            if a["id"] != arch:
                continue
            if self.find(a["name"]) >= 0:
                return self.no(409, "exists", "a character named %s exists; delete or rename it first" % a["name"])
            self.heroes.append({"name": a["name"], "class": a["class"], "level": a["level"], "played": self.now()})
            del self.deleted[k]
            return self.result("restore", a["name"], archive=a["id"])
        return self.no(404, "not_found", "no such archive")


# ---- the Skills page: GET /api/skills (mirrors tools/uishots/fixtures_skills.go, card uishotsskills; V: dumped from the Go fixture served with
# -class sorceress, schema watch.skills/1). Three small fake trees (Skill N), a hero of 18 with 2 unspent; the three plan skills sit in the second tree
# row 1 (@0..@2 below). Nothing in it depends on the class but the name, the three plan skills and the "class" word. ----
SKILLS_CLASSES = {"sorceress": ("Sorceress", ["Frozen Armor", "Ice Bolt", "Glacial Spike"]), "paladin": ("Paladin", ["Might", "Holy Fire", "Blessed Hammer"])}
SKILLS_VIEW = (
    "{\"schema\":\"watch.skills/1\",\"available\":true,\"class\":\"Sorceress\",\"level\":18,\"unspent\":2,\"spent\":10,\"trees\":[{\"tab\":1,\"spent\":7,\"w\":"
    "300,\"h\":504,\"nodes\":[{\"id\":1,\"name\":\"Skill 1\",\"row\":1,\"col\":1,\"x\":18,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"kind\":\"activ"
    "e\",\"base\":4,\"level\":4,\"state\":\"learned\",\"canAdd\":true},{\"id\":2,\"name\":\"Skill 2\",\"row\":1,\"col\":2,\"x\":118,\"y\":10,\"w\":64,\"h\":64,\"reqL"
    "evel\":6,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":3,\"name\":\"Skill 3\",\"row\":1,\"col\""
    ":3,\"x\":218,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"kind\":\"active\",\"base\":3,\"bonus\":1,\"level\":4,\"state\":\"learned\",\"canAdd\""
    ":true},{\"id\":4,\"name\":\"Skill 4\",\"row\":2,\"col\":1,\"x\":18,\"y\":94,\"w\":64,\"h\":64,\"reqLevel\":12,\"maxLevel\":20,\"passive\":true,\"kind\":\"pas"
    "sive\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":5,\"name\":\"Skill 5\",\"row\":2,\"col\":3,\"x\":218,\"y\":94,\"w\":64,\"h\":64,"
    "\"reqLevel\":12,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":6,\"name\":\"Skill 6\",\"row\":3"
    ",\"col\":2,\"x\":118,\"y\":178,\"w\":64,\"h\":64,\"reqLevel\":18,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\""
    ":true},{\"id\":7,\"name\":\"Skill 7\",\"row\":4,\"col\":1,\"x\":18,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxLevel\":20,\"aura\":true,\"kind\":\"aura\""
    ",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 24\"},{\"id\":8,\"name\":\"Skill 8\",\"row\":4,\"col\":3,\"x\""
    ":218,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxLevel\":20,\"passive\":true,\"kind\":\"passive\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd"
    "\":false,\"why\":\"needs character level 24\"},{\"id\":9,\"name\":\"Skill 9\",\"row\":5,\"col\":2,\"x\":118,\"y\":346,\"w\":64,\"h\":64,\"reqLevel\":30,\"ma"
    "xLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 30\"},{\"id\":10,\"name\":\"S"
    "kill 10\",\"row\":6,\"col\":1,\"x\":18,\"y\":430,\"w\":64,\"h\":64,\"reqLevel\":36,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"lock"
    "ed\",\"canAdd\":false,\"why\":\"needs character level 36\"},{\"id\":11,\"name\":\"Skill 11\",\"row\":6,\"col\":3,\"x\":218,\"y\":430,\"w\":64,\"h\":64,\"req"
    "Level\":36,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 36\"}]},{\"t"
    "ab\":2,\"spent\":3,\"w\":300,\"h\":504,\"nodes\":[{\"id\":12,\"name\":\"@0\",\"row\":1,\"col\":1,\"x\":18,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":"
    "20,\"passive\":true,\"kind\":\"passive\",\"base\":2,\"level\":2,\"state\":\"learned\",\"canAdd\":true},{\"id\":13,\"name\":\"@1\",\"row\":1,\"col\":2,\"x\":11"
    "8,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"kind\":\"active\",\"base\":1,\"level\":1,\"state\":\"learned\",\"canAdd\":true},{\"id\":14,\"na"
    "me\":\"@2\",\"row\":1,\"col\":3,\"x\":218,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"aura\":true,\"kind\":\"aura\",\"base\":0,\"level\":0,\"sta"
    "te\":\"learnable\",\"canAdd\":true},{\"id\":15,\"name\":\"Skill 15\",\"row\":2,\"col\":1,\"x\":18,\"y\":94,\"w\":64,\"h\":64,\"reqLevel\":12,\"maxLevel\":20,"
    "\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":16,\"name\":\"Skill 16\",\"row\":2,\"col\":3,\"x\":218,\"y\":94,\"w"
    "\":64,\"h\":64,\"reqLevel\":12,\"maxLevel\":20,\"passive\":true,\"kind\":\"passive\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id"
    "\":17,\"name\":\"Skill 17\",\"row\":3,\"col\":2,\"x\":118,\"y\":178,\"w\":64,\"h\":64,\"reqLevel\":18,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":"
    "0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":18,\"name\":\"Skill 18\",\"row\":4,\"col\":1,\"x\":18,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxLev"
    "el\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 24\"},{\"id\":19,\"name\":\"Skill"
    " 19\",\"row\":4,\"col\":3,\"x\":218,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\""
    ",\"canAdd\":false,\"why\":\"needs character level 24\"},{\"id\":20,\"name\":\"Skill 20\",\"row\":5,\"col\":2,\"x\":118,\"y\":346,\"w\":64,\"h\":64,\"reqLev"
    "el\":30,\"maxLevel\":20,\"passive\":true,\"kind\":\"passive\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character lev"
    "el 30\"},{\"id\":21,\"name\":\"Skill 21\",\"row\":6,\"col\":1,\"x\":18,\"y\":430,\"w\":64,\"h\":64,\"reqLevel\":36,\"maxLevel\":20,\"aura\":true,\"kind\":\"au"
    "ra\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 36\"},{\"id\":22,\"name\":\"Skill 22\",\"row\":6,\"col\":"
    "3,\"x\":218,\"y\":430,\"w\":64,\"h\":64,\"reqLevel\":36,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"wh"
    "y\":\"needs character level 36\"}]},{\"tab\":3,\"spent\":0,\"w\":300,\"h\":504,\"nodes\":[{\"id\":23,\"name\":\"Skill 23\",\"row\":1,\"col\":1,\"x\":18,\"y\""
    ":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":24,\"name\""
    ":\"Skill 24\",\"row\":1,\"col\":2,\"x\":118,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxLevel\":20,\"passive\":true,\"kind\":\"passive\",\"base\":0,\"leve"
    "l\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":25,\"name\":\"Skill 25\",\"row\":1,\"col\":3,\"x\":218,\"y\":10,\"w\":64,\"h\":64,\"reqLevel\":6,\"maxL"
    "evel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":26,\"name\":\"Skill 26\",\"row\":2,\"col\":1,\"x\":18,\""
    "y\":94,\"w\":64,\"h\":64,\"reqLevel\":12,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":27,\"na"
    "me\":\"Skill 27\",\"row\":2,\"col\":3,\"x\":218,\"y\":94,\"w\":64,\"h\":64,\"reqLevel\":12,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\""
    ":\"learnable\",\"canAdd\":true},{\"id\":28,\"name\":\"Skill 28\",\"row\":3,\"col\":2,\"x\":118,\"y\":178,\"w\":64,\"h\":64,\"reqLevel\":18,\"maxLevel\":20,\""
    "passive\":true,\"aura\":true,\"kind\":\"passive\",\"base\":0,\"level\":0,\"state\":\"learnable\",\"canAdd\":true},{\"id\":29,\"name\":\"Skill 29\",\"row\":"
    "4,\"col\":1,\"x\":18,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":fa"
    "lse,\"why\":\"needs character level 24\"},{\"id\":30,\"name\":\"Skill 30\",\"row\":4,\"col\":3,\"x\":218,\"y\":262,\"w\":64,\"h\":64,\"reqLevel\":24,\"maxL"
    "evel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 24\"},{\"id\":31,\"name\":\"Ski"
    "ll 31\",\"row\":5,\"col\":2,\"x\":118,\"y\":346,\"w\":64,\"h\":64,\"reqLevel\":30,\"maxLevel\":20,\"kind\":\"active\",\"base\":0,\"level\":0,\"state\":\"locke"
    "d\",\"canAdd\":false,\"why\":\"needs character level 30\"},{\"id\":32,\"name\":\"Skill 32\",\"row\":6,\"col\":1,\"x\":18,\"y\":430,\"w\":64,\"h\":64,\"reqLe"
    "vel\":36,\"maxLevel\":20,\"passive\":true,\"kind\":\"passive\",\"base\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character le"
    "vel 36\"},{\"id\":33,\"name\":\"Skill 33\",\"row\":6,\"col\":3,\"x\":218,\"y\":430,\"w\":64,\"h\":64,\"reqLevel\":36,\"maxLevel\":20,\"kind\":\"active\",\"bas"
    "e\":0,\"level\":0,\"state\":\"locked\",\"canAdd\":false,\"why\":\"needs character level 36\"}]}],\"allocate\":false}"
)


def skills_view(cls):
    """The viewer's class argument; an unknown class is a Paladin (mountSkills), as in the Go fixture."""
    name, plan = SKILLS_CLASSES.get(cls.lower(), SKILLS_CLASSES["paladin"])
    raw = SKILLS_VIEW
    for i, p in enumerate(plan):
        raw = raw.replace("@%d" % i, p)
    return dict(json.loads(raw), **{"class": name})


SKILLS_CLASS = "sorceress"  # main() sets it from --class (the viewer's -class flag, default sorceress)


# ---- the Build desk: GET /api/hero/build (+ ?detail=), POST /api/hero/build, POST /api/respec (mirrors tools/uishots/fixtures_build.go,
# card uishotsbuild; words of internal/points and internal/watch/pointsapi.go). A Sorceress at level 14 in town, as the Go fixture serves it. ----
B_SKILLS = ("Frozen Armor", "Ice Bolt", "Glacial Spike")
B_PREVIEW = [{"clvl": c, "skills": [{"skill": B_SKILLS[k], "points": n}], "stats": {"vit": 5}} for c, k, n in ((2, 0, 1), (6, 2, 2), (14, 1, 1), (30, 0, 2))]
B_LEVEL, B_GOLD, B_PRICE = 14, 1240, 2400  # price = 1000 + 100 * level (V respec params of the Go fixture)
B_FREE = "This spends your free respec at Akara."
B_USED = "Your free respec is used. The paid respec is not available yet, so nothing was spent."
B_NOPLAN = "No plan is chosen yet: pick one, there is nothing to respec."
B_RUNNING = "A respec is already running. Wait for it to finish."
B_PLAN_END = "Plan: %s. The plan from level 30 is not supported yet, so points stop at the end of this table."
# card id, name, identity, variants (table, label, why); V: read from GET /api/hero/build of the Go fixture
B_CARDS = [
    ("sorceress_blizzard", "Sorceress Blizzard", "Teleporting cold caster.",
     [("sorceress_normal30", "Leveling to level 30", "The plan for the first thirty levels."),
      ("primary-blizzard", "Blizzard plan, first version", "The original Blizzard point list.")]),
    ("sorceress_fire", "Sorceress Fire Ball", "Fire caster, simple and strong early.",
     [("sorceress_fire_normal30", "Leveling to level 30", "The plan for the first thirty levels.")]),
    ("sorceress_lightning", "Sorceress Lightning", "Chain Lightning caster.",
     [("fallback-lightning", "Lightning plan, original", "The first Lightning point list; older heroes still run it.")]),
    ("sololeveling_sorceress", "Sorceress, SoloLeveling orders (experimental)", "Every Sorceress skill order of the SoloLeveling bot, kept as data.", [])]
B_TABLES = [v[0] for c in B_CARDS for v in c[3]]
B_SUMMARY = {"sorceress_fire": "Fire Bolt then Fire Ball is the simplest strong early caster. Fire immunes in Nightmare and Hell cut farming. Experimental in the bot today."}
B_WORDS = {"build:sololeveling_sorceress": "Sorceress, SoloLeveling orders (experimental)", "build:sorceress_blizzard": "Sorceress Blizzard",
           "build:sorceress_fire": "Sorceress Fire Ball", "build:sorceress_lightning": "Sorceress Lightning", "status:blocked": "Blocked",
           "status:held": "Held point", "status:off_plan": "Off plan", "status:on_plan": "On plan", "status:paused": "Paused",
           "table:fallback-lightning": "Lightning plan, original", "table:fallback-lightning-v2": "Lightning plan",
           "table:fallback-lightning-v3": "Lightning plan, veteran rows (newer)", "table:primary-blizzard": "Blizzard plan, first version",
           "table:sololeveling_sorceress_blizzballer": "Blizzard and Fire Ball order", "table:sololeveling_sorceress_blova": "Blizzard and Nova order",
           "table:sololeveling_sorceress_cold": "Pure cold order", "table:sololeveling_sorceress_leveling": "Fire Ball leveling order",
           "table:sololeveling_sorceress_meteorb": "Meteor and Fire Ball order", "table:sololeveling_sorceress_start": "Opening order, Charged Bolt and Nova",
           "table:sorceress_blizzard_endgame90": "Full plan to level 90", "table:sorceress_fire_normal30": "Leveling to level 30",
           "table:sorceress_normal30": "Leveling to level 30"}


def card_of(table):
    for c in B_CARDS:
        for v in c[3]:
            if v[0] == table:
                return c, v
    return None, None


def variant_view(v, default):
    return {"name": v[0], "label": v[1], "why": v[2], "tier": "supported", "default": default, "recommended": default}


def build_detail(card_id):
    c = next((c for c in B_CARDS if c[0] == card_id), None)
    if not c:
        return 404, {"ok": False, "code": "no_build", "error": 'catalog: no build "%s"' % card_id}
    vs = [dict(variant_view(v, k == 0), preview=B_PREVIEW) for k, v in enumerate(c[3])]
    # U: the summary of the cards other than Fire Ball is a stand-in; pros, cons and ratings are empty as in the Go fixture
    return 200, {"id": c[0], "name": c[1], "class": "sorceress", "identity": c[2], "summary": B_SUMMARY.get(c[0], c[2]), "pros": [], "cons": [],
                 "ratings": [], "tables": [v[0] for v in c[3]], "variants": vs}


class BuildDesk:
    """Stateful build picker. ok: no plan yet, a choose locks it (Auto-spend turns on), a confirmed respec stores the order and the next GET shows
    it running (no engine, the plan does not change). refuse: the hero follows a locked plan with the free respec used. Same checks and words as
    points.Desk.SetBuild / SwitchPlan."""

    def __init__(self, scenario):
        self.build, self.at, self.rev, self.running = "", 0, 0, False
        self.used = scenario == "refuse"
        if self.used:
            self.build, self.at = "sorceress_normal30", 12

    def switch(self):
        """points.Desk.switchState: the legal flag, the spend, the sentence or the one reason why not."""
        if not self.build:
            return {"on": True, "legal": False, "why": B_NOPLAN}
        if self.running:
            return {"on": True, "legal": False, "why": B_RUNNING}
        if self.used:
            return {"on": True, "legal": False, "price": B_PRICE, "why": B_USED}
        return {"on": True, "legal": True, "spend": "free", "sentence": B_FREE}

    def view(self):
        sw = self.switch()
        note = sw.get("sentence") or sw["why"]
        card, var = card_of(self.build)
        state = {"locked": bool(self.build), "autoSpend": bool(self.build), "respecs": 0, "rev": self.rev, "planId": "", "planName": ""}
        road = {"road": [], "status": {"code": "off_plan", "label": "Off plan", "reason": "The hero is not following a plan."},
                "meter": {"done": 0, "row": 0, "total": 0, "level": B_LEVEL, "text": "No plan rows to follow."},
                "handoff": {"who": "you", "label": "You spend your points; the bot waits."},
                "autoSpend": {"on": False, "rev": self.rev, "label": "Let the bot spend my points", "text": "Off: points stay unspent until you place them."},
                "gold": {"price": B_PRICE, "have": B_GOLD, "affordable": False, "button": "none", "text": "No plan is chosen, so there is nothing to respec."},
                "waiting": "Points are waiting for you to place them. Turn on Auto-spend to let the bot do it."}
        v = {"class": "Sorceress", "level": B_LEVEL, "autoAlloc": True, "state": state, "unspent": {"stat": 3, "skill": 1}, "spent": 0,
             "builds": [{"name": t, "label": t, "class": "Sorceress", "tier": "supported", "preview": B_PREVIEW} for t in B_TABLES],
             "cards": [{"id": c[0], "name": c[1], "class": "sorceress", "identity": c[2], "ratings": [],
                        "variants": [variant_view(x, k == 0) for k, x in enumerate(c[3])]} for c in B_CARDS],
             "respec": {"price": B_PRICE, "available": sw["legal"], "note": note, "switch": sw}, "road": road, "words": B_WORDS}
        if card:
            state.update(build=self.build, label=self.build, lockedAtLevel=self.at, planId=self.build, planName=card[1], tier="supported")
            rows = [dict(clvl=r["clvl"], skills=["%s +%d" % (x["skill"], x["points"]) for x in r["skills"]], stats=["Vitality +5"],
                         state="done" if r["clvl"] < B_LEVEL else "current" if r["clvl"] == B_LEVEL else "ahead") for r in B_PREVIEW]
            for r in rows:
                r["text"] = "Level %d: %s, %s" % (r["clvl"], ", ".join(r["skills"]), ", ".join(r["stats"]))
            cur = next(r for r in rows if r["state"] == "current")
            road.update(road=rows, plan=card[1], status={"code": "on_plan", "label": "On plan", "reason": "The bot is spending your points from the plan."},
                        meter={"done": 2, "row": 3, "total": 4, "level": B_LEVEL, "text": "Level 14: 2 of 4 rows done."},
                        handoff={"who": "bot", "label": "The bot spends your points."},
                        next=dict(clvl=cur["clvl"], held=False, skills=cur["skills"], stats=cur["stats"],
                                  text="Next point: %s, %s (level %d row)." % (", ".join(cur["skills"]), ", ".join(cur["stats"]), cur["clvl"])),
                        gold=dict(road["gold"], button="ready" if sw["legal"] else "blocked", text="Changing plan means a respec. " + note))
            road["autoSpend"].update(on=True, text="On: the bot places every point as it comes.")
            road.pop("waiting")
            v["plan"] = B_PLAN_END % card[1]
        return v

    @staticmethod
    def no(status, code, reason, **more):
        return status, dict({"ok": False, "code": code, "reason": reason}, **more)

    def post_build(self, b):
        name = b.get("build") if isinstance(b.get("build"), str) else ""
        if not name.strip():
            return 400, {"ok": False, "code": "body", "error": 'send {"build": "<name>"}'}
        if not card_of(name)[0]:
            return self.no(400, "unknown_build", 'no build named "%s"' % name)
        if self.build:
            if self.build == name:
                return 200, {"ok": True, "already": True}
            c, v = card_of(self.build)
            return self.no(409, "locked", "this hero follows %s, %s since level %d; changing plan is a respec, order it with POST /api/respec" % (c[1], v[1], self.at))
        self.build, self.at, self.rev = name, B_LEVEL, 1
        return 200, {"ok": True, "tier": "supported"}

    def post_respec(self, b):
        name = b.get("build") if isinstance(b.get("build"), str) else ""
        spend = b.get("spend") if isinstance(b.get("spend"), str) else ""
        if not name.strip() or spend not in ("", "free", "gold"):
            return 400, {"ok": False, "code": "body", "error": 'send {"build": "<name>", "confirm": true, "spend": "free" or "gold"}'}
        if not card_of(name)[0]:
            return self.no(400, "unknown_build", 'no build named "%s"' % name)
        if self.build == name:
            return 200, {"ok": True, "already": True}
        sw = self.switch()
        if not sw["legal"]:
            return self.no(409, "not_now", sw["why"])
        if spend and spend != sw["spend"]:
            return self.no(409, "changed", "The cost changed since you looked. " + sw["sentence"], needsConfirm=True, spend=sw["spend"])
        if b.get("confirm") is not True:
            return self.no(409, "confirm", "%s Confirm to switch to %s." % (sw["sentence"], name), needsConfirm=True, tier="supported", spend=sw["spend"])
        self.running, self.rev = True, self.rev + 1
        return 200, {"ok": True, "tier": "supported", "spend": sw["spend"]}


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
        self.chars = CharsDesk(scenario, now)
        self.build = BuildDesk(scenario)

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
        if path in BODY_FIELDS:
            return self.chars.post(path, body)
        if path == "/api/hero/build":
            return self.build.post_build(body)
        if path == "/api/respec":
            return self.build.post_respec(body)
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

        def read_body(self):
            # HttpLiveApi (dart:io) posts Transfer-Encoding: chunked; curl and the tests post Content-Length.
            if "chunked" in (self.headers.get("Transfer-Encoding") or "").lower():
                out = b""
                while True:
                    n = int((self.rfile.readline().split(b";")[0].strip()) or b"0", 16)
                    if n == 0:
                        while self.rfile.readline().strip():  # trailers, then the blank line
                            pass
                        return out
                    out += self.rfile.read(n)
                    self.rfile.readline()
            return self.rfile.read(int(self.headers.get("Content-Length") or 0))

        def do_POST(self):
            raw = self.read_body()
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
            if route == "characters/rules":
                return self.reply(200, RULES)
            if route == "skills":
                return self.reply(200, skills_view(SKILLS_CLASS))
            if route == "plans":
                q = urllib.parse.parse_qs(self.path.partition("?")[2])
                return self.reply(*plans_view((q.get("class") or [""])[0]))
            if fx and route == "characters" and not self.headers.get("Referer"):  # a page (Referer) keeps its frozen ?chars= pictures
                return self.reply(200, fx.chars.view())
            if fx and route == "hero/build" and not self.headers.get("Referer"):  # a page (Referer) keeps its frozen picture
                det = urllib.parse.parse_qs(self.path.partition("?")[2]).get("detail", [""])[0]
                return self.reply(*(build_detail(det) if det else (200, fx.build.view())))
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
    global SKILLS_CLASS
    SKILLS_CLASS = opt("--class", "UIREPLAY_CLASS") or SKILLS_CLASS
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
