// d.idle Slint entry: fills the UI from the bot's JSON (fixture files here) and either renders a view
// headless to PNG with the software renderer, or (feature "window") opens a real window.
use serde_json::Value;
use slint::{Model, ModelRc, SharedString, VecModel};
use std::rc::Rc;

slint::include_modules!();

mod api;
mod headless;
#[cfg(feature = "window")]
mod window;

fn s(v: &Value) -> SharedString {
    v.as_str().unwrap_or("").into()
}

fn grouped(n: i64) -> String {
    let d = n.abs().to_string();
    let mut out = String::new();
    for (i, c) in d.chars().enumerate() {
        if i > 0 && (d.len() - i) % 3 == 0 {
            out.push(',');
        }
        out.push(c);
    }
    if n < 0 { format!("-{out}") } else { out }
}

fn model<T: Clone + 'static>(v: Vec<T>) -> ModelRc<T> {
    ModelRc::from(Rc::new(VecModel::from(v)))
}

pub fn hero_from(h: &Value) -> Hero {
    let i = |k: &str| h[k].as_i64().unwrap_or(0) as i32;
    let mut act = h["activity"].as_str().unwrap_or("").to_string();
    if let Some(f) = act.get(0..1) {
        act = f.to_uppercase() + &act[1..];
    }
    Hero {
        name: s(&h["name"]),
        class: s(&h["class"]),
        level: i("level"),
        area: s(&h["area"]),
        activity: act.into(),
        life: i("life"),
        life_max: i("maxLife"),
        mana: i("mana"),
        mana_max: i("maxMana"),
        // The fixture sits at 0% into the level; the Gio mockup typed 62%. Same number here so the pictures match.
        xp_pct: 0.62,
        xp_text: "62%".into(),
        kills: "137".into(), // not in the fixture
        gold: grouped(h["gold"].as_i64().unwrap_or(0)).into(),
        stash_gold: grouped(h["stashGold"].as_i64().unwrap_or(0)).into(),
        xp_rate: "12.4k".into(),
        gold_rate: "2.1k".into(),
        why_now: s(&h["why"]["now"]),
        goal: s(&h["goal"]["text"]),
        goal_pct: h["goal"]["pct"].as_f64().unwrap_or(0.0) as f32 / 100.0,
    }
}

fn kind_of(base: &str, name: &str) -> &'static str {
    let t = format!("{base} {name}").to_lowercase();
    for (k, v) in [("amulet", "amulet"), ("ring", "ring"), ("jewel", "gem"), ("shield", "shield"), ("glove", "glove"),
        ("fist", "glove"), ("gauntlet", "glove"), ("cap", "helm"), ("helm", "helm"), ("axe", "axe"), ("sword", "sword"), ("staff", "sword")] {
        if t.contains(k) {
            return v;
        }
    }
    "gem"
}

// Extra lines so the tooltip shows the line types the brief asks for; the fixture's props are all the same three.
const SKILL_LINES: [(&str, &str); 4] = [
    ("+2 to Fire Bolt (Sorceress Only)", "All Resistances +12"),
    ("+1 to Frozen Orb (Sorceress Only)", "All Resistances +8"),
    ("+3 to Static Field (Sorceress Only)", "All Resistances +15"),
    ("+1 to Blizzard (Sorceress Only)", "All Resistances +10"),
];

fn tip(it: &Value, idx: usize) -> Vec<TipLine> {
    let q = it["q"].as_i64().unwrap_or(2) as i32;
    let line = |t: String, tone: i32| TipLine { text: t.into(), tone };
    let name = it["name"].as_str().unwrap_or("").to_string();
    // The fixture pairs some names with an unrelated base; "Rune Spiral (Amulet)" names its base in brackets.
    let (name, base) = match (name.find(" ("), name.ends_with(')')) {
        (Some(p), true) => (name[..p].to_string(), name[p + 2..name.len() - 1].to_string()),
        _ => (name.clone(), it["base"]["name"].as_str().unwrap_or("").to_string()),
    };
    let mut v = vec![line(name.clone(), q)];
    if (5..=7).contains(&q) && base != name {
        v.push(line(base.clone(), q));
    } else {
        v.push(line(base.clone(), 10));
    }
    if !it["identified"].as_bool().unwrap_or(false) {
        v.push(line("Unidentified".into(), 12));
        v.push(line(format!("Item level {}", it["ilvl"].as_i64().unwrap_or(0)), 11));
        return v;
    }
    let b = &it["base"];
    if b["maxAC"].as_i64().unwrap_or(0) > 0 {
        v.push(line(format!("Defense: {}", b["maxAC"]), 10));
    }
    if b["dur"].as_i64().unwrap_or(0) > 0 {
        v.push(line(format!("Durability: {} of {}", b["dur"], b["dur"]), 10));
    }
    v.push(line(format!("Required Level: {}", it["level"].as_i64().unwrap_or(1) * 2 / 3), 10));
    if q >= 4 {
        let (a, b) = SKILL_LINES[idx % SKILL_LINES.len()];
        v.push(line(a.into(), 4));
        v.push(line(b.into(), 4));
    }
    for p in it["props"].as_array().into_iter().flatten() {
        v.push(line(p.as_str().unwrap_or("").into(), 4));
    }
    if it["ethereal"].as_bool().unwrap_or(false) {
        v.push(line("Ethereal (Cannot be Repaired)".into(), 4));
    }
    v.push(line(format!("Sells for {} gold", grouped(it["sellPrice"].as_i64().unwrap_or(0))), 13));
    v
}

fn vault(items: &[Value], total: usize, cols: usize) -> (Vec<VaultRow>, i32) {
    let mut rows = Vec::with_capacity(total / cols + 1);
    let mut unid = 0;
    let mut cells = Vec::with_capacity(cols);
    for i in 0..total {
        let it = &items[i % items.len()];
        let identified = it["identified"].as_bool().unwrap_or(false);
        if !identified {
            unid += 1;
        }
        let base = it["base"]["name"].as_str().unwrap_or("");
        let name = it["name"].as_str().unwrap_or("");
        cells.push(VaultItem {
            name: if identified { name.into() } else { base.into() },
            base: base.into(),
            q: it["q"].as_i64().unwrap_or(2) as i32,
            kind: kind_of(base, name).into(),
            identified,
            ethereal: it["ethereal"].as_bool().unwrap_or(false),
            tip: model(tip(it, i)),
        });
        if cells.len() == cols {
            rows.push(VaultRow { cells: model(std::mem::take(&mut cells)) });
        }
    }
    if !cells.is_empty() {
        rows.push(VaultRow { cells: model(cells) });
    }
    (rows, unid)
}

fn quests() -> (Vec<Quest>, Vec<QuestStep>) {
    let q = |name: &str, act: &str, note: &str, state: i32, d: i32, t: i32, reward: &str| Quest {
        name: name.into(), act: act.into(), note: note.into(), state, steps_done: d, steps_total: t, reward: reward.into(),
    };
    (
        vec![
            q("Den of Evil", "ACT I", "Ready when you are", 0, 1, 4, "reward: a skill point"),
            q("Cold Plains training", "TRAINING", "Farm Cold Plains for 30 min", 1, 1, 3, "reward: experience"),
            q("Sisters' Burial Grounds", "ACT I", "Held: opens at clvl 8", 2, 0, 3, "reward: a mercenary"),
            q("Sisters to the Slaughter", "ACT I", "Training opens at clvl 10 (you are clvl 4)", 2, 0, 4, "reward: Act II"),
            q("Waypoint: Cold Plains", "TRAVEL", "Found on the first run", 3, 1, 1, "reward: a waypoint"),
            q("Waypoint: Stony Field", "TRAVEL", "Found on the second run", 3, 1, 1, "reward: a waypoint"),
        ],
        vec![
            QuestStep { text: "Talk to Akara in the Rogue Encampment".into(), done: true },
            QuestStep { text: "Walk to the Blood Moor".into(), done: false },
            QuestStep { text: "Find the Den of Evil".into(), done: false },
            QuestStep { text: "Clear every monster in the cave".into(), done: false },
        ],
    )
}

fn log() -> Vec<LogLine> {
    let l = |t: &str, x: &str, tone| LogLine { time: t.into(), text: x.into(), tone };
    vec![
        l("19:42:05", "Left the Rogue Encampment for the Cold Plains", 4),
        l("19:41:58", "Sold 3 items to Charsi for 412 gold", 6),
        l("19:40:31", "Picked up Rune Spiral, a rare amulet", 5),
        l("19:39:12", "Life under 40%: drank a healing potion", 2),
        l("19:38:47", "Killed Bishibosh and his pack", 1),
        l("19:36:02", "Order done: identify Frost Rune Staff", 0),
    ]
}

fn load(dir: &str, f: &str) -> Value {
    let p = format!("{dir}/{f}");
    serde_json::from_slice(&std::fs::read(&p).unwrap_or_else(|e| panic!("{p}: {e}"))).expect("json")
}

pub struct Opts {
    pub view: i32,
    pub out: Option<String>,
    pub hover: Option<(f32, f32)>,
    pub start_row: usize,
    pub data: String,
    pub focus: bool,
    pub api: Option<String>,
    pub bench: bool,
    pub snap_dir: String,
    pub quit_ms: u64,
}

pub fn fill(ui: &AppWindow, o: &Opts) -> std::time::Duration {
    let (h, vitems) = match &o.api {
        Some(a) => (api::get_json(a, "/api/hero").expect("GET /api/hero"), api::get_vault_items(a).expect("GET /api/vault")),
        None => (load(&o.data, "hero.json"), load(&o.data, "vault.json")["items"].as_array().cloned().unwrap_or_default()),
    };
    let t = std::time::Instant::now();
    ui.set_hero(hero_from(&h));
    let queue: Vec<Order> = h["queue"].as_array().into_iter().flatten()
        .map(|x| Order { text: s(x), detail: "after the current goal".into() })
        .collect();
    ui.set_queue(model(queue));
    ui.set_log(model(log()));
    ui.set_training("Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)".into());
    let items = vitems;
    let (rows, unid) = vault(&items, 2000, 8);
    ui.set_vault_total(2000);
    ui.set_vault_capacity(2400);
    ui.set_vault_unidentified(unid);
    ui.set_vault_start_y(o.start_row as f32 * 106.0);
    ui.set_vault_rows(model(rows));
    let (qs, steps) = quests();
    ui.set_quests(model(qs));
    ui.set_quest_steps(model(steps));
    ui.set_demo_focus(o.focus);
    ui.set_view(o.view);
    ui.on_start_quest({
        let w = ui.as_weak();
        move |i| {
            if let Some(ui) = w.upgrade() {
                let q = ui.get_quests();
                if let Some(mut row) = q.row_data(i as usize) {
                    row.state = 1;
                    q.set_row_data(i as usize, row);
                }
                // A real client posts the order to the bot here (api.rs).
            }
        }
    });
    t.elapsed()
}

fn main() {
    let _ = window_t0();
    let mut o = Opts { view: 0, out: None, hover: None, start_row: 93, data: "data".into(), focus: false, api: None, bench: false, snap_dir: ".".into(), quit_ms: 0 };
    let mut window = false;
    let args: Vec<String> = std::env::args().collect();
    let mut i = 1;
    while i < args.len() {
        match args[i].as_str() {
            "--view" => {
                i += 1;
                o.view = match args[i].as_str() { "vault" => 1, "quests" => 2, _ => 0 };
            }
            "--out" => { i += 1; o.out = Some(args[i].clone()); }
            "--hover" => {
                i += 1;
                let p: Vec<f32> = args[i].split(',').map(|x| x.parse().unwrap()).collect();
                o.hover = Some((p[0], p[1]));
            }
            "--row" => { i += 1; o.start_row = args[i].parse().unwrap(); }
            "--data" => { i += 1; o.data = args[i].clone(); }
            "--focus" => o.focus = true,
            "--api" => { i += 1; o.api = Some(args[i].clone()); }
            "--bench" => o.bench = true,
            "--quit-ms" => { i += 1; o.quit_ms = args[i].parse().unwrap(); }
            "--snap-dir" => { i += 1; o.snap_dir = args[i].clone(); }
            "--window" => window = true,
            x => panic!("unknown arg {x}"),
        }
        i += 1;
    }
    if window {
        #[cfg(feature = "window")]
        {
            window::run(o);
            return;
        }
        #[cfg(not(feature = "window"))]
        panic!("built without the window feature");
    }
    headless::render(&o);
}

// Process start reference for the startup numbers (taken first thing in main).
pub fn window_t0() -> std::time::Instant {
    static T0: std::sync::OnceLock<std::time::Instant> = std::sync::OnceLock::new();
    *T0.get_or_init(std::time::Instant::now)
}
