// DOM goldens and behaviour tests of the cockpit's Needs you panel and the strip (progress, health), in a
// stub DOM: each state is rendered through the panel's own mount/update and compared with <panel>_<state>.txt in this
// directory (UPDATE=1 rewrites). Usage: node dom.js path/to/web/panels
const assert = require('assert'), fs = require('fs'), path = require('path'), { load, mk } = require('../panel_harness.js');
const dir = process.argv[2];

function node(tag, cls, text) {
  const e = mk(tag);
  e.className = cls || '';
  let own = '';
  Object.defineProperty(e, 'textContent', { get: () => own, set: (v) => { own = v; e.children.length = 0; }, enumerable: true });
  if (text !== undefined) e.textContent = text;
  const app = e.append;
  e.append = (...k) => app(...k.map((x) => (typeof x === 'string' ? { tag: '#text', textContent: x, children: [], dataset: {}, attrs: {} } : x)));
  Object.defineProperty(e, 'lastChild', { get: () => e.children[e.children.length - 1] });
  e.togglePopover = () => { e.popOpen = !e.popOpen; };
  return e;
}
const ui = { clear(n) { n.children.length = 0; } };
const doc = { createElementNS: (ns, t) => node(t) };
function ctxFor(posts, store) {
  const root = node('div', 'd-panel'), body = node('div', 'd-slotbody');
  root.ownerDocument = doc;
  root.append(body);
  const c = { body, el: node, ui, hidden: false, st: '', toasts: [],
    hide(on) { c.hidden = !!on; root.hidden = !!on; }, state(s) { c.st = s; }, toast(sev, t) { c.toasts.push([sev, t]); },
    store: (k) => ({ get: () => (k in store ? store[k] : null), set: (v) => { store[k] = v; } }),
    post(p, b) { posts.push([p, b]); return Promise.resolve({ ok: true }); } };
  return { root, c };
}
function dump(e, ind) {
  if (e.tag === '#text') return e.textContent.trim() ? ind + JSON.stringify(e.textContent) + '\n' : '';
  const a = [];
  if (e.className) a.push('class=' + JSON.stringify(e.className));
  for (const k of Object.keys(e.dataset).sort()) a.push('data-' + k + '=' + JSON.stringify(e.dataset[k]));
  for (const k of Object.keys(e.attrs).sort()) a.push(k + '=' + JSON.stringify(e.attrs[k]));
  if (e.title) a.push('title=' + JSON.stringify(e.title));
  if (e.type) a.push('type=' + JSON.stringify(e.type));
  if (e.hidden) a.push('hidden');
  let s = ind + '<' + e.tag + (a.length ? ' ' + a.join(' ') : '') + '>' + (e.textContent ? ' ' + JSON.stringify(e.textContent) : '') + '\n';
  for (const k of e.children) s += dump(k, ind + '  ');
  return s;
}
let bad = 0;
function golden(id, st, got, c, hides) {
  const f = path.join(__dirname, id + '_' + st + '.txt');
  if (process.env.UPDATE === '1') { fs.writeFileSync(f, got); return; }
  if (!fs.existsSync(f)) { console.error('missing golden ' + f); bad++; return; }
  if (fs.readFileSync(f, 'utf8') !== got) { console.error('golden differs: ' + f + '\n' + got); bad++; }
  assert.strictEqual(c.hidden, !!hides, id + ' ' + st + ' hidden');
}
const panel = (id) => load(path.join(dir, id, 'panel.js'), { Notification: undefined });
function render(id, data, store) {
  const P = panel(id), posts = [], { root, c } = ctxFor(posts, store || {});
  const api = P.mount(root, c);
  api.update(data);
  return { P, root, c, api, posts };
}

const need = (id, sev, text, sub, actions) => ({ id, kind: 'k', sev, text, sub, actions: actions || [] });
const verb = (label, post, body) => ({ label, post, body });
const gear = need('gear', 'danger', 'Weapon broken', 'repair is about 180 gold', [verb('Repair now', '/api/repair', { why: 'gear' })]);
const raven = Object.assign(need('raven', 'warn', 'Go for Blood Raven at level 9?', '', [verb('Go now', '/api/orders', { verb: 'go', zone: 'Cold Plains' }), verb('Not yet', '/api/journey/hold')]), { kind: 'proposal' });
const belt = need('belt', 'info', 'Belt is empty', 'buy potions in town', [verb('Buy', '/api/buy')]);
const merc = need('merc', 'warn', 'Mercenary is dead', '', [verb('Revive', '/api/merc/revive')]);
const parked = need('playcap:parked', 'warn', 'Parked: waiting for you', 'tap Start on a quest, or any order, to send the hero on', [verb('Resume', '/api/playcap/resume', {})]);
const soon = need('playcap:soon', 'info', 'The hero checks in at the cap in 8 min', 'any tap on the dashboard restarts the clock');
const training = need('training:Sisters to the Slaughter', 'info', 'Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)', '', []);
const stash = need('stash', 'info', 'Stash is full', '', []);
const glance = (o) => Object.assign({ schema: 'watch.glance/1', needs: [], health: {}, progress: {} }, o);

// ---- needs-you
const NY = {
  empty: [], 'one-red': [gear], 'red-amber': [raven, gear], 'five-rows': [gear, raven, belt, merc, stash],
  parked: [parked], 'check-in-soon': [soon], training: [training],
};
for (const [st, needs] of Object.entries(NY)) {
  const r = render('needs-you', glance({ needs }));
  golden('needs-you', st, dump(r.root, ''), r.c, needs.length === 0);
}
{ // severity order, the overflow line and the cap of the visible rows
  const r = render('needs-you', glance({ needs: NY['five-rows'] }));
  const rows = r.root.children[0].children[1].children;
  assert.strictEqual(rows.length, 3, 'three rows');
  assert.deepStrictEqual(rows.map((x) => x.dataset.id), ['gear', 'merc', 'belt'], 'worst first, then the order of the reply; the proposal is not shown (ADR 0034)');
  const more = r.root.children[0].children[0].children[1]; // the header's button: "+2 more" in place of the "..."
  assert.strictEqual(more.textContent, '+1 more');
  more.fire('click');
  assert.ok(r.root.children[0].children[2].popOpen, 'the header button opens the popover');
  assert.strictEqual(r.root.children[0].children[2].children[0].children.length, 4, 'the popover lists the four statements');
  assert.strictEqual(render('needs-you', glance({ needs: [gear] })).root.children[0].children[0].children[1].textContent, '...', 'the dots when nothing overflows');
}
{ // no buttons and no questions (card uilive2, ADR 0034): a proposal is not shown, a statement has no actions
  const only = render('needs-you', glance({ needs: [raven] }));
  assert.strictEqual(only.c.hidden, true, 'a question alone hides the panel');
  const r = render('needs-you', glance({ needs: [gear] }));
  const row = r.root.children[0].children[1].children[0];
  assert.deepStrictEqual(row.children.map((x) => x.className), ['n-shape', 'n-t'], 'a row is a shape and a text, no buttons');
  assert.deepStrictEqual(r.posts, []);
}
{ // the panel hides when the needs go away and when the reply fails; an identical reply is not redrawn
  const r = render('needs-you', glance({ needs: [gear] }));
  assert.strictEqual(r.c.hidden, false);
  const first = r.root.children[0].children[1].children[0];
  r.api.update(glance({ needs: [gear] }));
  assert.strictEqual(r.root.children[0].children[1].children[0], first, 'same reply, same nodes');
  r.api.update(glance({ needs: [] }));
  assert.strictEqual(r.c.hidden, true);
  r.api.update(glance({ needs: [gear] }));
  assert.strictEqual(r.c.hidden, false);
  r.api.update(null);
  assert.strictEqual(r.c.hidden, true);
}
{ // notifications: off by default, a NEW red row only, and the first reply never pings
  const sent = [];
  function N(t, o) { sent.push([t, o.tag]); }
  N.permission = 'granted'; N.requestPermission = () => {};
  const P = load(path.join(dir, 'needs-you', 'panel.js'), { Notification: N });
  const store = {}, posts = [], { root, c } = ctxFor(posts, store);
  const api = P.mount(root, c);
  api.update(glance({ needs: [gear] }));
  api.update(glance({ needs: [gear, need('life', 'danger', 'Life is low')] }));
  assert.deepStrictEqual(sent, [], 'off by default');
  const pop = root.children[0].children[2];
  const sw = pop.children[1];
  assert.strictEqual(sw.attrs.role, 'switch');
  assert.strictEqual(sw.attrs['aria-checked'], 'false');
  sw.fire('click');
  assert.strictEqual(store.notify, '1');
  assert.strictEqual(sw.attrs['aria-checked'], 'true');
  api.update(glance({ needs: [gear, need('life', 'danger', 'Life is low'), raven]}));
  assert.deepStrictEqual(sent, [], 'an amber row or a known red one does not ping');
  api.update(glance({ needs: [gear, need('life', 'danger', 'Life is low'), need('dead', 'danger', 'Mercenary is dead', 'revive')] }));
  assert.deepStrictEqual(sent, [['Mercenary is dead', 'dead']], 'a new red row pings once');
  api.update(glance({ needs: [gear, need('life', 'danger', 'Life is low'), need('dead', 'danger', 'Mercenary is dead', 'revive')] }));
  assert.strictEqual(sent.length, 1);
  const P2 = load(path.join(dir, 'needs-you', 'panel.js'), { Notification: N });
  const { root: r3, c: c3 } = ctxFor([], { notify: '1' });
  const a3 = P2.mount(r3, c3);
  a3.update(glance({ needs: [gear] }));
  assert.strictEqual(sent.length, 1, 'a page that opens on a red row does not ping');
}

// ---- progress
const lvl = (o) => Object.assign({ from: 7, to: 8, pct: 62, etaSeconds: 1500 }, o);
const series = [8e3, 9e3, 9.5e3, 1e4, 11e3, 10e3, 12e3, 12.4e3];
const PG = {
  measuring: { level: lvl({ pct: 4, etaSeconds: null }), xpPerHour: null, xpSeries: [], goldPerHour: null, goldSeries: [] },
  full: { level: lvl(), xpPerHour: 12400, xpSeries: series, goldPerHour: 2100, goldSeries: [1900, 2000, 2100] },
  nohero: { level: { from: 0, to: 0, pct: null, etaSeconds: null }, xpPerHour: null, xpSeries: [], goldPerHour: null, goldSeries: [] },
};
for (const [st, progress] of Object.entries(PG)) {
  const r = render('progress', glance({ progress }));
  golden('progress', st, dump(r.root, ''), r.c, false);
}
{
  const P = panel('progress');
  assert.strictEqual(P.short(12400), '12.4k'); assert.strictEqual(P.short(950), '950'); assert.strictEqual(P.short(null), '');
  assert.strictEqual(P.eta(1500), 'about 25 min'); assert.strictEqual(P.eta(7800), 'about 2 h 10 min'); assert.strictEqual(P.eta(3600), 'about 1 h'); assert.strictEqual(P.eta(null), '');
  assert.deepStrictEqual(JSON.parse(JSON.stringify(P.points([0, 5, 10]))), [[2, 13], [30, 8], [58, 3]]); assert.deepStrictEqual(JSON.parse(JSON.stringify(P.points([3, 3]))), [[2, 8], [58, 8]]); assert.strictEqual(P.points([3]).length, 0);
  assert.strictEqual(render('progress', glance({ progress: PG.full })).root.children[0].children[0].children.length, 3, 'head, meter row, rates');
  assert.ok(render('progress', glance({ progress: PG.measuring })).c.st === 'ready');
  assert.strictEqual(render('progress', glance({})).c.hidden, false, 'an empty progress object still draws');
  assert.strictEqual(render('progress', null).c.hidden, true);
}

// ---- health
const L = (light, word, detail) => ({ light, word, detail });
const HV = { life: L('ok', '150/150'), gear: L('ok', 'sound'), readiness: L('ok', 'safe'), merc: L('ok', 'Iron Wolf'), supplies: L('ok', 'stocked') };
const HS = {
  'all-ok': HV,
  'gear-broken': Object.assign({}, HV, { gear: L('bad', 'broken', 'The weapon is broken.'), readiness: L('warn', 'risky', 'Lightning resistance is under the line.') }),
  'two-unknown': Object.assign({}, HV, { merc: { light: 'unknown', word: 'unknown' }, supplies: { light: 'unknown', word: 'unknown' } }),
};
for (const [st, health] of Object.entries(HS)) {
  const r = render('health', glance({ health }));
  golden('health', st, dump(r.root, ''), r.c, false);
}
{
  const P = panel('health');
  assert.strictEqual(P.worst(HV), 'ok'); assert.strictEqual(P.worst(HS['gear-broken']), 'bad'); assert.strictEqual(P.worst({}), 'unknown');
  assert.strictEqual(P.wordOf({ light: 'unknown', word: 'unknown' }), 'not reported'); assert.strictEqual(P.lightOf({ light: 'purple' }), 'unknown');
  const r = render('health', glance({ health: HS['two-unknown'] }));
  r.root.children[0].children[0].fire('click');
  assert.ok(r.root.children[0].children[1].popOpen);
  const out = dump(r.root, '');
  assert.ok(out.includes('"not reported"'), 'unknown says not reported');
  assert.ok(out.includes('data-l="unknown"'), 'and is drawn hollow');
}

if (bad) process.exit(1);
console.log('ok');
