// d.idle UI spike in C raylib 5.5: Live hero + quest strip, Vault grid with hover tooltip and glow, same 1280x800 fixture as the
// Slint and Flutter spikes. One file, no raygui. Build: build.sh. Facts about measurements are in docs/research/ui-mac-window-raylib-2026-12-10.md.
// Section markers "// ---- widget: X" are counted by count_widgets.sh for the code-size comparison.
#define _GNU_SOURCE
#include "raylib.h"
#include "rlgl.h"
#include <arpa/inet.h>
#include <math.h>
#include <pthread.h>
#include <stdatomic.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/resource.h>
#include <sys/socket.h>
#include <time.h>
#include <unistd.h>

extern void glfwPostEmptyEvent(void);                  // linked from raylib's bundled GLFW; wakes EnableEventWaiting
extern const unsigned char *glGetString(unsigned int); // GL_VENDOR/RENDERER/VERSION, printed once

#define W 1280
#define H 800
#define NCELLS 2000

static double mono(void) {
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec + t.tv_nsec / 1e9;
}

// ---- tokens (experiments/flutter-mac/lib/theme/tokens.dart, "ember")
#define HEX(v) ((Color){((v) >> 16) & 255, ((v) >> 8) & 255, (v) & 255, 255})
static Color A(Color c, int a) { c.a = a; return c; }
static const Color BG = HEX(0x0B0908), PANEL_T = HEX(0x1C1814), PANEL_B = HEX(0x15120F), INSET = HEX(0x0E0C0A), LINE = HEX(0x2C2620),
	LINE_S = HEX(0x453B30), TEXT = HEX(0xEDE4D3), DIM = HEX(0xBDAE98), MUTE = HEX(0x9C8B76), GOLDC = HEX(0xC9A24F), GOLDB = HEX(0xE9CB7A),
	ON_GOLD = HEX(0x1B1305), LIFE = HEX(0xD9463A), LIFE_D = HEX(0x7A1A14), MANA = HEX(0x4D86E8), MANA_D = HEX(0x1C3A7A), GOOD = HEX(0x7DCB86);
static const Color RARITY[8] = {HEX(0x9D978D), HEX(0xE4DED3), HEX(0xE4DED3), HEX(0x8495FF), HEX(0xF1DE6E), HEX(0x55D46E), HEX(0xCDAE70), HEX(0xF2A23A)};

// ---- state
static float S = 1;      // font/raster scale (backing scale or offscreen scale)
static double gT = 0;    // effect clock; frozen while the window is unfocused
static int view = 0;     // 0 live 1 vault 2 quests (not built)
static float scrollY = 0;
static int hoverCell = -1;
static double hoverSince = 0;
static Vector2 mouseOv = {-1, -1};
static int haveMouseOv = 0;

typedef struct {
	char name[48], cls[24], area[40], activity[64], goal[64], queue[2][64];
	int level, life, maxLife, mana, maxMana, xp, xpLevel, xpNext, gold, nqueue, ok;
} Hero;
typedef struct {
	char name[48], kind[16], props[6][64];
	int q, ident, nprops, sell;
} Item;
static Hero hero;
static pthread_mutex_t heroMu = PTHREAD_MUTEX_INITIALIZER;
static Item items[160];
static int nitems = 0;
static const char *apiAddr = NULL;
static atomic_int sseCount;

// ---- widget: tiny API client (HTTP/1.0 GET over loopback, SSE reader, hand-rolled JSON scan; no JSON library in the toolbox)
static char *http_get(const char *addr, const char *path) {
	char host[64];
	int port = 80;
	strncpy(host, addr, sizeof host - 1);
	host[sizeof host - 1] = 0;
	char *c = strchr(host, ':');
	if (c) { *c = 0; port = atoi(c + 1); }
	int fd = socket(AF_INET, SOCK_STREAM, 0);
	struct sockaddr_in sa = {.sin_family = AF_INET, .sin_port = htons(port)};
	inet_pton(AF_INET, host, &sa.sin_addr);
	if (fd < 0 || connect(fd, (struct sockaddr *)&sa, sizeof sa) < 0) { if (fd >= 0) close(fd); return NULL; }
	char req[256];
	int n = snprintf(req, sizeof req, "GET %s HTTP/1.0\r\nHost: %s\r\nAccept: application/json\r\n\r\n", path, addr);
	if (write(fd, req, n) != n) { close(fd); return NULL; }
	size_t cap = 1 << 16, len = 0;
	char *buf = malloc(cap);
	for (;;) {
		if (len + 4096 > cap) buf = realloc(buf, cap *= 2);
		ssize_t r = read(fd, buf + len, cap - len - 1);
		if (r <= 0) break;
		len += r;
	}
	close(fd);
	buf[len] = 0;
	char *body = strstr(buf, "\r\n\r\n");
	if (!body || strncmp(buf + 9, "200", 3)) { free(buf); return NULL; }
	char *out = strdup(body + 4);
	free(buf);
	return out;
}
static const char *jkey(const char *s, const char *key) { // pointer just after "key":
	char pat[64];
	snprintf(pat, sizeof pat, "\"%s\":", key);
	const char *p = strstr(s, pat);
	return p ? p + strlen(pat) : NULL;
}
static int jint(const char *s, const char *key, int def) { const char *p = jkey(s, key); return p ? atoi(p) : def; }
static void jstr(const char *s, const char *key, char *out, size_t n) {
	const char *p = jkey(s, key);
	out[0] = 0;
	if (!p || *p != '"') return;
	size_t i = 0;
	for (p++; *p && *p != '"' && i + 1 < n; p++) {
		if (*p == '\\' && p[1]) p++;
		out[i++] = *p;
	}
	out[i] = 0;
}
static void parse_hero(const char *j) {
	Hero h = {0};
	jstr(j, "name", h.name, sizeof h.name);
	jstr(j, "class", h.cls, sizeof h.cls);
	jstr(j, "area", h.area, sizeof h.area);
	jstr(j, "activity", h.activity, sizeof h.activity);
	h.level = jint(j, "level", 1); h.life = jint(j, "life", 0); h.maxLife = jint(j, "maxLife", 1);
	h.mana = jint(j, "mana", 0); h.maxMana = jint(j, "maxMana", 1); h.xp = jint(j, "xp", 0);
	h.xpLevel = jint(j, "xpLevel", 0); h.xpNext = jint(j, "xpNext", 1); h.gold = jint(j, "gold", 0);
	const char *g = jkey(j, "goal");
	if (g) jstr(g, "text", h.goal, sizeof h.goal);
	const char *q = jkey(j, "queue");
	if (q && *q == '[') {
		for (q++; h.nqueue < 2 && *q == '"'; ) {
			size_t i = 0;
			for (q++; *q && *q != '"' && i < 63; q++) h.queue[h.nqueue][i++] = *q;
			h.queue[h.nqueue++][i] = 0;
			q += (*q == '"'); if (*q == ',') q++;
		}
	}
	h.ok = 1;
	pthread_mutex_lock(&heroMu);
	hero = h;
	pthread_mutex_unlock(&heroMu);
}
static int rarity_of(const char *q) {
	static const char *n[] = {"low", "normal", "superior", "magic", "rare", "set", "unique", "crafted"};
	for (int i = 0; i < 8; i++) if (!strcmp(q, n[i])) return i;
	return 1;
}
static void parse_vault(const char *j) {
	const char *p = j;
	while (nitems < 160 && (p = strstr(p, "{\"id\":\"v-"))) {
		const char *nx = strstr(p + 8, "{\"id\":\"v-");
		size_t len = nx ? (size_t)(nx - p) : strlen(p);
		char *c = strndup(p, len);
		Item *it = &items[nitems++];
		memset(it, 0, sizeof *it);
		char q[16];
		jstr(c, "name", it->name, sizeof it->name);
		jstr(c, "quality", q, sizeof q);
		// the API's kind is only set for jewels, so classify by name for the icon
		const char *nm = it->name;
		strcpy(it->kind, strstr(nm, "Jewel") ? "jewel" : strstr(nm, "Amulet") ? "amulet" : strstr(nm, "Ring") ? "ring" : strstr(nm, "Shield") || strstr(nm, "Cap") || strstr(nm, "Stormshield") ? "shield" :
			strstr(nm, "Boots") || strstr(nm, "Gloves") || strstr(nm, "Fist") ? "boots" : "weapon");
		it->q = rarity_of(q);
		it->ident = strstr(c, "\"identified\":false") == NULL;
		it->sell = jint(c, "sellPrice", 0);
		const char *pr = jkey(c, "props");
		if (pr && *pr == '[') {
			for (pr++; it->nprops < 6 && *pr == '"'; ) {
				size_t i = 0;
				for (pr++; *pr && *pr != '"' && i < 63; pr++) it->props[it->nprops][i++] = *pr;
				it->props[it->nprops++][i] = 0;
				pr += (*pr == '"'); if (*pr == ',') pr++;
			}
		}
		free(c);
		p += 8;
	}
}
static void fetch_all(void) {
	char *j = http_get(apiAddr, "/api/hero");
	if (j) { parse_hero(j); free(j); }
}
static void *sse_thread(void *arg) {
	(void)arg;
	for (;;) {
		char host[64]; int port = 80;
		strncpy(host, apiAddr, 63); host[63] = 0;
		char *c = strchr(host, ':'); if (c) { *c = 0; port = atoi(c + 1); }
		int fd = socket(AF_INET, SOCK_STREAM, 0);
		struct sockaddr_in sa = {.sin_family = AF_INET, .sin_port = htons(port)};
		inet_pton(AF_INET, host, &sa.sin_addr);
		if (fd >= 0 && connect(fd, (struct sockaddr *)&sa, sizeof sa) == 0) {
			char req[160];
			int n = snprintf(req, sizeof req, "GET /api/events HTTP/1.1\r\nHost: %s\r\nAccept: text/event-stream\r\n\r\n", apiAddr);
			if (write(fd, req, n) == n) {
				char buf[2048]; size_t have = 0;
				for (;;) {
					ssize_t r = read(fd, buf + have, sizeof buf - 1 - have);
					if (r <= 0) break;
					have += r; buf[have] = 0;
					char *ev;
					while ((ev = strstr(buf, "event: change"))) { // each change: re-read the hero, wake the UI loop
						atomic_fetch_add(&sseCount, 1);
						fetch_all();
						glfwPostEmptyEvent();
						size_t cut = (ev - buf) + 13;
						memmove(buf, buf + cut, have - cut + 1); have -= cut;
					}
					if (have > 1024) { memmove(buf, buf + have - 64, 65); have = 64; }
				}
			}
		}
		if (fd >= 0) close(fd);
		sleep(2);
	}
	return NULL;
}

// ---- widget: text (font cache by face and size, letter spacing, align helpers)
static const char *FACES[3] = {"fonts/FiraSans-Regular.ttf", "fonts/FiraSans-SemiBold.ttf", "fonts/Cinzel-Bold.ttf"};
enum { BODY, SEMI, DISP };
static struct { int face, size; Font f; } fcache[48];
static int nfc = 0;
#define KF 1.17f // raylib sizes a font by ascent+descent, not by em: scale up to match the em sizes of the other spikes
static Font *F(int face, int size) {
	for (int i = 0; i < nfc; i++) if (fcache[i].face == face && fcache[i].size == size) return &fcache[i].f;
	static int cps[128 + 2], ncp = 0;
	if (!ncp) { for (int c = 32; c < 127; c++) cps[ncp++] = c; cps[ncp++] = 0xB7; }
	fcache[nfc].face = face; fcache[nfc].size = size;
	fcache[nfc].f = LoadFontEx(FACES[face], (int)(size * KF * S + 0.5f), cps, ncp);
	SetTextureFilter(fcache[nfc].f.texture, TEXTURE_FILTER_BILINEAR);
	return &fcache[nfc++].f;
}
static float tw(int face, int size, const char *s, float sp) { return MeasureTextEx(*F(face, size), s, size * KF, sp).x; }
static void tx(int face, int size, float x, float cy, const char *s, Color c, float sp) {
	DrawTextEx(*F(face, size), s, (Vector2){floorf(x), floorf(cy - size * 0.66f)}, size * KF, sp, c);
}
static void txr(int face, int size, float xr, float cy, const char *s, Color c, float sp) { tx(face, size, xr - tw(face, size, s, sp), cy, s, c, sp); }
static void txc(int face, int size, float xc, float cy, const char *s, Color c, float sp) { tx(face, size, xc - tw(face, size, s, sp) / 2, cy, s, c, sp); }

// ---- widget: panel (rounded gradient box with border, shadow and halo through one fragment shader)
static Shader psh;
static Texture2D white;
static int uTint, uSz, uPad, uRad, uBw, uGlow, uShadow, uTm, uTop, uBot, uBor, uGlc;
static void setv4(int loc, Color c) { float v[4] = {c.r / 255.f, c.g / 255.f, c.b / 255.f, c.a / 255.f}; SetShaderValue(psh, loc, v, SHADER_UNIFORM_VEC4); }
static void setf(int loc, float f) { SetShaderValue(psh, loc, &f, SHADER_UNIFORM_FLOAT); }
static void rr(float x, float y, float w, float h, float r, Color top, Color bot, Color border, float bw, float shadow, Color glowc, float glow) {
	float pad = (shadow > 0 || glow > 0) ? 28 : 2;
	BeginShaderMode(psh);
	float sz[2] = {w, h};
	SetShaderValue(psh, uSz, sz, SHADER_UNIFORM_VEC2);
	setf(uTint, 0); setf(uPad, pad); setf(uRad, r); setf(uBw, bw); setf(uGlow, glow); setf(uShadow, shadow); setf(uTm, (float)gT);
	setv4(uTop, top); setv4(uBot, bot); setv4(uBor, border); setv4(uGlc, glowc);
	DrawTexturePro(white, (Rectangle){0, 0, 4, 4}, (Rectangle){x - pad, y - pad, w + 2 * pad, h + 2 * pad}, (Vector2){0, 0}, 0, WHITE);
	EndShaderMode();
}
static void panel(float x, float y, float w, float h) { rr(x, y, w, h, 12, PANEL_T, PANEL_B, LINE, 1, 18, BLANK, 0); }
static void box(float x, float y, float w, float h, float r, Color fill, Color border) { rr(x, y, w, h, r, fill, fill, border, 1, 0, BLANK, 0); }
static void bar(float x, float y, float w, float h, float frac, Color a, Color b) {
	box(x, y, w, h, h / 2, INSET, LINE);
	float fw = fmaxf(0, fminf(1, frac)) * w;
	if (fw > h) rr(x, y, fw, h, h / 2, a, b, BLANK, 0, 0, BLANK, 0);
}
static void icon(int kind, float cx, float cy, float s, Color c) { // simple geometric stand-ins for the vector icons (no icon font in the toolbox)
	switch (kind) {
	case 0: DrawRing((Vector2){cx, cy}, s / 2 - 1.6f, s / 2, 0, 360, 28, c); break;                  // ring
	case 1: DrawPolyLinesEx((Vector2){cx, cy}, 4, s * 0.62f, 0, 1.6f, c); break;                    // diamond (jewel, amulet)
	case 2: rr(cx - s * .42f, cy - s * .42f, s * .84f, s * .84f, 3, BLANK, BLANK, c, 1.6f, 0, BLANK, 0); break; // shield / armor
	case 3: DrawLineEx((Vector2){cx - s * .4f, cy + s * .4f}, (Vector2){cx + s * .4f, cy - s * .4f}, 2.2f, c); break; // blade
	case 4: DrawPolyLinesEx((Vector2){cx, cy}, 3, s * .55f, -90, 1.6f, c); break;                    // triangle (boots, gloves)
	default: DrawCircleV((Vector2){cx, cy}, s * .16f, c);
	}
}
static void label_line(float x, float y, float w, const char *title) { // Cinzel panel title with the rule that runs to the right edge
	tx(DISP, 13, x, y, title, GOLDB, 1.6f);
	float tx1 = x + tw(DISP, 13, title, 1.6f) + 12;
	DrawRectangle((int)tx1, (int)y, (int)(x + w - tx1), 1, A(LINE_S, 120));
}

// ---- widget: scroll grid (virtualised rows, wheel, clamp, thumb, hit test)
#define COLS 10
#define CW 114
#define CH 104
#define PX 122
#define PY 116
#define GX 24
#define GY 182
static float maxScroll(void) { return (NCELLS / COLS) * PY - (H - GY) - 8 + 8; }
static int kind_of(const Item *it) {
	return !strcmp(it->kind, "jewel") || !strcmp(it->kind, "amulet") ? 1 : !strcmp(it->kind, "ring") ? 0 : !strcmp(it->kind, "shield") ? 2 : !strcmp(it->kind, "boots") ? 4 : 3;
}
// Pass 1: every visible cell background in ONE draw call (uniforms set once, border colour in the vertex tint). One draw call per cell
// cost about 0.3 ms each through Apple's GL, which made a scroll frame 44 ms (docs: "first version").
static void cells_background(int r0, int r1) {
	BeginShaderMode(psh);
	float sz[2] = {CW, CH};
	SetShaderValue(psh, uSz, sz, SHADER_UNIFORM_VEC2);
	setf(uTint, 1); setf(uPad, 2); setf(uRad, 8); setf(uBw, 1); setf(uGlow, 0); setf(uShadow, 0); setf(uTm, 0);
	setv4(uTop, HEX(0x211D18)); setv4(uBot, HEX(0x14110E)); setv4(uBor, WHITE); setv4(uGlc, BLANK);
	for (int r = r0; r <= r1 && r * COLS < NCELLS; r++)
		for (int c = 0; c < COLS; c++) {
			int i = r * COLS + c;
			Item *it = &items[i % nitems];
			Color b = it->q >= 4 ? A(RARITY[it->q], 110) : LINE;
			DrawTexturePro(white, (Rectangle){0, 0, 4, 4}, (Rectangle){GX + c * PX - 2, GY + r * PY - scrollY - 2, CW + 4, CH + 4}, (Vector2){0, 0}, 0, b);
		}
	EndShaderMode();
}
// Pass 2: icons, names and badges with the default shader (text quads batch by font texture).
static void cell_contents(int i, float x, float y) {
	Item *it = &items[i % nitems];
	Color rc = RARITY[it->q];
	icon(kind_of(it), x + CW / 2, y + 36, 26, it->ident ? rc : MUTE);
	char l1[48] = "", l2[48] = "", t[48];
	strcpy(t, it->ident ? it->name : "Unidentified");
	char *w = strtok(t, " ");
	int second = 0; // greedy word wrap, two lines at most, 100 px wide
	while (w) {
		char tryl[96];
		snprintf(tryl, sizeof tryl, "%s%s%s", second ? l2 : l1, (second ? l2 : l1)[0] ? " " : "", w);
		if (!second && tw(SEMI, 11, tryl, 0) > 100) { second = 1; snprintf(tryl, sizeof tryl, "%s", w); }
		snprintf(second ? l2 : l1, 48, "%s", tryl);
		w = strtok(NULL, " ");
	}
	Color nc = it->ident ? rc : DIM;
	if (l2[0]) { txc(SEMI, 11, x + CW / 2, y + CH - 28, l1, nc, 0); txc(SEMI, 11, x + CW / 2, y + CH - 14, l2, nc, 0); }
	else txc(SEMI, 11, x + CW / 2, y + CH - 14, l1, nc, 0);
	if (!it->ident) { DrawCircleV((Vector2){x + 15, y + 15}, 8, GOLDC); txc(SEMI, 11, x + 15, y + 15, "?", ON_GOLD, 0); }
	if (i % 7 == 4) txr(SEMI, 10, x + CW - 8, y + 12, "ETH", MUTE, 0.6f);
}
static int cell_at(float mx, float my) {
	if (my < GY || mx < GX) return -1;
	float fy = my - GY + scrollY;
	int col = (int)((mx - GX) / PX), row = (int)(fy / PY);
	if (col >= COLS || (mx - GX) - col * PX > CW || fy - row * PY > CH) return -1;
	int i = row * COLS + col;
	return i < NCELLS ? i : -1;
}
// ---- widget: tooltip (box, title, rule, centred lines, halo that pulses in the rarity colour)
static void draw_tooltip(int i, float cx, float cy) {
	Item *it = &items[i % nitems];
	Color rc = RARITY[it->q];
	const char *lines[8]; Color lc[8]; int n = 0;
	char buf[32], sell[48];
	if (i == 23) { // the bake-off tooltip text
		static const char *fx[] = {"Required Level: 24", "+2 to Fire Ball (Sorceress Only)", "+1 to Warmth (Sorceress Only)", "All Resistances +12", "+38 to Mana", "Regenerate Mana 15%", "Sells for 4,210 gold"};
		for (int k = 0; k < 7; k++) { lines[n] = fx[k]; lc[n++] = k == 0 ? TEXT : k == 6 ? MUTE : HEX(0x9FA6FF); }
		rc = RARITY[4];
	} else {
		snprintf(buf, sizeof buf, "Required Level: %d", 4 + (i * 7) % 40);
		lines[n] = buf; lc[n++] = TEXT;
		for (int k = 0; k < it->nprops; k++) { lines[n] = it->props[k]; lc[n++] = HEX(0x9FA6FF); }
		snprintf(sell, sizeof sell, "Sells for %d gold", it->sell);
		lines[n] = sell; lc[n++] = MUTE;
	}
	float tw_ = 300, th = 84 + n * 23 + 16;
	float x = cx, y = cy - 8;
	if (x + tw_ > W - 8) x = W - 8 - tw_;
	if (y + th > H - 8) y = H - 8 - th;
	rr(x, y, tw_, th, 10, HEX(0x090807), HEX(0x050403), A(rc, 160), 1.2f, 22, rc, 0.55f);
	const char *name = i == 23 ? "Rune Spiral" : it->ident ? items[i % nitems].name : "Unidentified";
	txc(DISP, 17, x + tw_ / 2, y + 26, name, rc, 0.4f);
	txc(DISP, 14, x + tw_ / 2, y + 46, i == 23 ? "Amulet" : items[i % nitems].kind, rc, 0.2f);
	DrawRectangle((int)(x + 40), (int)(y + 62), (int)(tw_ - 80), 1, A(LINE_S, 200));
	for (int k = 0; k < n; k++) txc(SEMI, 14, x + tw_ / 2, y + 84 + k * 23, lines[k], lc[k], 0);
}

// ---- views
static const char *LOG[6][3] = {{"19:42:08", "kill", "Killed Rakanishu, the lightning-enchanted champion"}, {"19:41:51", "loot", "Picked up Rune Spiral (Amulet), a rare amulet"},
	{"19:41:20", "quest", "The Search for Cain: Cairn Stones found, step 3 of 4"}, {"19:40:02", "town", "Back from town: 4 potions bought, 180 gold"},
	{"19:38:44", "warn", "Life under 40%: drank a healing potion"}, {"19:37:10", "info", "Order done: farm Cold Plains for 20 min"}};
static void commas(char *o, int v) { char t[24]; snprintf(t, sizeof t, "%d", v); int n = strlen(t), j = 0; for (int i = 0; i < n; i++) { if (i && (n - i) % 3 == 0) o[j++] = ','; o[j++] = t[i]; } o[j] = 0; }
static void topbar(const Hero *h) {
	rr(0, 0, W, 59, 0, HEX(0x15120F), HEX(0x100E0B), BLANK, 0, 0, BLANK, 0);
	DrawRectangle(0, 59, W, 1, LINE);
	icon(1, 36, 29, 26, GOLDC);
	tx(DISP, 18, 58, 29, "D.IDLE", GOLDB, 1.2f);
	static const char *tabs[3] = {"Live", "Vault", "Quests"};
	static const float tx0[3] = {166, 228, 296}, tw0[3] = {62, 68, 76};
	for (int i = 0; i < 3; i++) {
		if (i == view) { rr(tx0[i], 6, tw0[i], 53, 0, A(GOLDC, 22), A(GOLDC, 6), BLANK, 0, 0, BLANK, 0); DrawRectangle((int)tx0[i], 57, (int)tw0[i], 2, GOLDC); }
		txc(SEMI, 15, tx0[i] + tw0[i] / 2, 29, tabs[i], i == view ? GOLDB : DIM, 0);
	}
	char who[96], cl[64];
	snprintf(cl, sizeof cl, "%s \xC2\xB7 clvl %d", h->cls, h->level);
	snprintf(who, sizeof who, "%s", h->name);
	float xr = W - 24;
	txr(BODY, 14, xr, 29, cl, DIM, 0);
	float cw_ = tw(BODY, 14, cl, 0);
	txr(SEMI, 14, xr - cw_ - 8, 29, who, TEXT, 0);
	float nx = xr - cw_ - 8 - tw(SEMI, 14, who, 0) - 16;
	DrawRectangle((int)nx, 18, 1, 24, LINE);
	txr(SEMI, 14, nx - 16, 29, "Questing", GOLDB, 0);
	DrawCircle((int)(nx - 16 - tw(SEMI, 14, "Questing", 0) - 12), 29, 3.5f, GOLDB);
}
static void live_view(const Hero *h) {
	char b[96], c1[24], c2[24];
	// hero panel
	panel(24, 84, 773, 289);
	rr(44, 104, 76, 76, 38, HEX(0x211D18), HEX(0x14110E), GOLDC, 2, 0, GOLDC, 0.25f);
	icon(1, 82, 142, 30, GOLDB);
	tx(DISP, 30, 140, 129, h->name, TEXT, 0.6f);
	snprintf(b, sizeof b, "%s  \xC2\xB7  Character level %d", h->cls, h->level);
	tx(BODY, 15, 140, 161, b, DIM, 0);
	box(672, 129, 106, 28, 14, A(GOLDC, 20), A(GOLDC, 110));
	DrawCircle(688, 143, 3.5f, GOLDB);
	tx(SEMI, 11, 699, 143, "QUESTING", GOLDB, 0.9f);
	tx(SEMI, 11, 62, 205, "LIFE", MUTE, 0.9f); icon(0, 50, 205, 9, MUTE);
	snprintf(b, sizeof b, "%d / %d", h->life, h->maxLife); txr(SEMI, 14, 398, 204, b, TEXT, 0);
	bar(44, 220, 354, 12, (float)h->life / h->maxLife, LIFE, LIFE_D);
	tx(SEMI, 11, 442, 205, "MANA", MUTE, 0.9f); icon(0, 430, 205, 9, MUTE);
	snprintf(b, sizeof b, "%d / %d", h->mana, h->maxMana); txr(SEMI, 14, 778, 204, b, TEXT, 0);
	bar(424, 220, 354, 12, (float)h->mana / h->maxMana, MANA, MANA_D);
	tx(SEMI, 11, 44, 257, "EXPERIENCE", MUTE, 0.9f);
	float xf = h->xpNext > h->xpLevel ? (float)(h->xp - h->xpLevel) / (h->xpNext - h->xpLevel) : 0;
	commas(c1, h->xpNext - h->xp);
	snprintf(b, sizeof b, "%d%% to clvl %d  \xC2\xB7  %s xp to go", (int)(xf * 100), h->level + 1, c1);
	txr(SEMI, 13, 778, 257, b, TEXT, 0);
	bar(44, 270, 734, 8, xf, GOLDC, HEX(0x8A6D2F));
	commas(c2, h->gold);
	const char *vals[4] = {h->area, "212", c2, "0"}, *labs[4] = {"AREA", "KILLS", "GOLD", "DEATHS"};
	for (int i = 0; i < 4; i++) {
		float x = 44 + i * 186.5f;
		box(x, 294, 173, 59, 8, INSET, LINE);
		rr(x + 12, 305, 36, 36, 18, HEX(0x1C1814), HEX(0x1C1814), LINE_S, 1, 0, BLANK, 0);
		icon(i % 2 ? 1 : 0, x + 30, 323, 14, DIM);
		tx(SEMI, i == 0 ? 14 : 17, x + 59, 317, vals[i], TEXT, 0);
		tx(SEMI, 11, x + 59, 336, labs[i], MUTE, 0.9f);
	}
	// quest strip
	panel(24, 386, 773, 193);
	label_line(44, 414, 753 - 100, "QUESTS");
	txr(BODY, 13, 778, 414, "Act I \xC2\xB7 Normal", DIM, 0);
	box(44, 436, 734, 45, 8, HEX(0x15120F), LINE);
	icon(0, 68, 459, 12, MUTE);
	tx(BODY, 14, 89, 459, "Training: Sisters to the Slaughter opens at clvl 10 (you are clvl 4)", DIM, 0);
	rr(44, 494, 734, 65, 8, A(GOLDC, 38), A(GOLDC, 10), A(GOLDC, 120), 1, 0, BLANK, 0);
	icon(1, 69, 526, 14, GOLDB);
	tx(SEMI, 15, 91, 517, "Den of Evil is ready", GOLDB, 0);
	tx(BODY, 13, 91, 538, "Akara \xC2\xB7 about 8 to 15 min \xC2\xB7 3 steps", DIM, 0);
	rr(673, 507, 92, 40, 8, GOLDB, GOLDC, BLANK, 0, 0, BLANK, 0);
	tx(SEMI, 14, 713, 527, "Start", ON_GOLD, 0.2f);
	DrawTriangle((Vector2){692, 519}, (Vector2){692, 535}, (Vector2){702, 527}, ON_GOLD); // winding makes this pointing right
	// orders
	panel(24, 592, 773, 183);
	label_line(44, 620, 733 - 70, "ORDERS");
	snprintf(b, sizeof b, "%d queued", h->nqueue + 1); txr(BODY, 13, 778, 620, b, DIM, 0);
	static const char *verbs[4] = {"Go to", "Town", "Pause", "More"};
	static const float vx[4] = {44, 147, 250, 355}, vw[4] = {92, 95, 92, 90};
	for (int i = 0; i < 4; i++) {
		if (i < 3) box(vx[i], 642, vw[i], 39, 8, HEX(0x1C1814), LINE_S);
		icon(i == 3 ? 5 : 0, vx[i] + 18, 662, 11, DIM);
		tx(SEMI, 14, vx[i] + 34, 662, verbs[i], TEXT, 0.2f);
	}
	const char *rows[3] = {h->goal, h->queue[0], h->queue[1]};
	for (int i = 0; i < 3; i++) {
		float y = 706 + i * 27;
		if (!rows[i][0]) continue;
		rr(44, y - 10, 20, 20, 10, BLANK, BLANK, LINE_S, 1, 0, BLANK, 0);
		snprintf(b, sizeof b, "%d", i + 1); txc(SEMI, 11, 54, y, b, DIM, 0);
		tx(BODY, 14, 78, y, rows[i], TEXT, 0);
		if (i == 0) tx(BODY, 12, 78 + tw(BODY, 14, rows[i], 0) + 8, y, "next", MUTE, 0);
	}
	// right column: now + activity
	panel(813, 84, 443, 161);
	label_line(834, 111, 402 - 50, "NOW");
	tx(DISP, 17, 834, 142, "The Search for Cain", GOLDB, 0.4f);
	tx(BODY, 14, 834, 167, "Step 3 of 4: Touch the Cairn Stones", TEXT, 0);
	for (int i = 0; i < 4; i++) rr(834 + i * 100.7f, 189, 96, 5, 2.5f, i < 3 ? GOLDC : INSET, i < 3 ? HEX(0x8A6D2F) : INSET, i < 3 ? BLANK : LINE, 1, 0, BLANK, 0);
	tx(BODY, 12, 856, 216, h->area[0] ? h->area : "Stony Field", DIM, 0);
	txr(BODY, 12, 1236, 216, "started 6 min ago", DIM, 0);
	panel(813, 262, 443, 513);
	label_line(834, 289, 402 - 60, "ACTIVITY");
	txr(BODY, 12, 1236, 289, "last 6", DIM, 0);
	for (int i = 0; i < 6; i++) {
		float y = 333 + i * 60;
		rr(834, y - 13, 26, 26, 13, HEX(0x1C1814), HEX(0x1C1814), LINE_S, 1, 0, BLANK, 0);
		icon(i % 3 ? 5 : 1, 847, y, 11, DIM);
		tx(BODY, 14, 872, y, LOG[i][2], TEXT, 0);
		tx(BODY, 11, 872, y + 18, LOG[i][0], MUTE, 0);
		if (i < 5) DrawRectangle(834, (int)y + 30, 402, 1, A(LINE, 160));
	}
}
static void vault_view(const Hero *h) {
	(void)h;
	tx(DISP, 22, 24, 96, "Vault", GOLDB, 0.4f);
	int unid = 0;
	for (int i = 0; i < NCELLS; i++) unid += !items[i % nitems].ident;
	char b[64], c[16];
	commas(c, NCELLS); snprintf(b, sizeof b, "%s items \xC2\xB7 %d not identified", c, unid);
	tx(BODY, 14, 119, 97, b, DIM, 0);
	tx(SEMI, 11, 1017, 91, "STASH SPACE", MUTE, 0.9f);
	txr(SEMI, 14, 1256, 90, "140 / 400", TEXT, 0);
	bar(1017, 104, 239, 6, 140 / 400.f, GOLDC, HEX(0x8A6D2F));
	static const char *chips[5] = {"All", "Weapons", "Armor", "Rings & amulets", "Jewels & runes"};
	static const char *cnt[5] = {"2,000", "571", "800", "401", "228"};
	float cx = 24;
	for (int i = 0; i < 5; i++) {
		float w = tw(SEMI, 14, chips[i], 0) + tw(SEMI, 11, cnt[i], 0) + 52;
		box(cx, 129, w, 35, 17, i == 0 ? A(GOLDC, 30) : HEX(0x15120F), i == 0 ? GOLDC : LINE_S);
		tx(SEMI, 14, cx + 18, 147, chips[i], i == 0 ? GOLDB : TEXT, 0);
		tx(SEMI, 11, cx + 28 + tw(SEMI, 14, chips[i], 0), 147, cnt[i], MUTE, 0);
		cx += w + 10;
	}
	rr(881, 126, 153, 40, 8, GOLDB, GOLDC, BLANK, 0, 0, BLANK, 0); tx(SEMI, 14, 905, 146, "Identify (343)", ON_GOLD, 0.2f);
	box(1043, 126, 113, 40, 8, HEX(0x1C1814), LINE_S); tx(SEMI, 14, 1068, 146, "Sell junk", TEXT, 0.2f);
	box(1167, 126, 89, 40, 8, HEX(0x1C1814), LINE_S); tx(SEMI, 14, 1190, 146, "Tidy", TEXT, 0.2f);
	// the grid: only rows that intersect the viewport are drawn
	rlDrawRenderBatchActive();
	BeginScissorMode(0, (int)(GY * S), (int)(W * S), (int)((H - GY) * S));
	int r0 = (int)(scrollY / PY), r1 = (int)((scrollY + H - GY) / PY) + 1;
	cells_background(r0, r1);
	for (int r = r0; r <= r1 && r * COLS < NCELLS; r++)
		for (int c2 = 0; c2 < COLS; c2++) cell_contents(r * COLS + c2, GX + c2 * PX, GY + r * PY - scrollY);
	if (hoverCell >= 0) { // the hovered cell gets its own halo draw on top
		float x = GX + (hoverCell % COLS) * PX, y = GY + (hoverCell / COLS) * PY - scrollY;
		rr(x, y, CW, CH, 8, HEX(0x211D18), HEX(0x14110E), GOLDB, 1.5f, 0, RARITY[items[hoverCell % nitems].q], 0.9f);
		cell_contents(hoverCell, x, y);
	}
	EndScissorMode();
	float tr = (H - GY) / (float)((NCELLS / COLS) * PY), th = fmaxf(30, (H - GY - 8) * tr);
	rr(1250, GY + (scrollY / maxScroll()) * (H - GY - 8 - th), 5, th, 2.5f, LINE_S, LINE_S, BLANK, 0, 0, BLANK, 0);
}

// ---- run harness: flags, timers, bench output
static int cmp(const void *a, const void *b) { double d = *(double *)a - *(double *)b; return d < 0 ? -1 : d > 0; }
static double pct(double *v, int n, double p) { qsort(v, n, sizeof *v, cmp); return v[(int)(p * (n - 1))] * 1000; }
static long rss_kb(void) {
	char cmd[64], l[64];
	snprintf(cmd, sizeof cmd, "ps -o rss= -p %d", getpid());
	FILE *f = popen(cmd, "r");
	long v = 0;
	if (f && fgets(l, sizeof l, f)) v = atol(l);
	if (f) pclose(f);
	return v;
}
static double cpu_s(void) { struct rusage r; getrusage(RUSAGE_SELF, &r); return r.ru_utime.tv_sec + r.ru_stime.tv_sec + (r.ru_utime.tv_usec + r.ru_stime.tv_usec) / 1e6; }

static void draw_ui(const Hero *h) {
	ClearBackground(BG);
	// ambient warm gradient behind the panels
	rr(0, 60, W, 740, 0, HEX(0x0E0B09), HEX(0x0A0807), BLANK, 0, 0, BLANK, 0);
	topbar(h);
	if (view == 0) live_view(h);
	else if (view == 1) vault_view(h);
	else { txc(DISP, 22, W / 2, 400, "Quests board: not built in this spike", DIM, 0.4f); }
	if (view == 1 && hoverCell >= 0 && mono() - hoverSince > 0.4) {
		Vector2 m = haveMouseOv ? mouseOv : GetMousePosition();
		int i = hoverCell, col = i % COLS;
		float x = GX + col * PX + CW + 4, y = GY + (i / COLS) * PY - scrollY;
		(void)m;
		draw_tooltip(i, x, y);
	}
}

int main(int argc, char **argv) {
	double t0 = mono();
	{ // inside a .app the shader and fonts sit in Contents/Resources
		char rp[600];
		snprintf(rp, sizeof rp, "%s../Resources", GetApplicationDirectory());
		if (DirectoryExists(rp)) ChangeDirectory(rp);
	}
	const char *shot = NULL, *bench = NULL;
	int quitMs = 0, offscreen = 0, cont = 0, effects = 1, glowFps = 0;
	float idleSec = 0;
	for (int i = 1; i < argc; i++) {
		if (!strcmp(argv[i], "--api") && i + 1 < argc) apiAddr = argv[++i];
		else if (!strcmp(argv[i], "--view") && i + 1 < argc) { const char *v = argv[++i]; view = !strcmp(v, "vault") ? 1 : !strcmp(v, "quests") ? 2 : 0; }
		else if (!strcmp(argv[i], "--hover") && i + 1 < argc) { sscanf(argv[++i], "%f,%f", &mouseOv.x, &mouseOv.y); haveMouseOv = 1; }
		else if (!strcmp(argv[i], "--shot") && i + 1 < argc) shot = argv[++i];
		else if (!strcmp(argv[i], "--offscreen") && i + 1 < argc) offscreen = atoi(argv[++i]);
		else if (!strcmp(argv[i], "--bench") && i + 1 < argc) bench = argv[++i];
		else if (!strcmp(argv[i], "--quit-ms") && i + 1 < argc) quitMs = atoi(argv[++i]);
		else if (!strcmp(argv[i], "--idle") && i + 1 < argc) idleSec = atof(argv[++i]);
		else if (!strcmp(argv[i], "--cont")) cont = 1;
		else if (!strcmp(argv[i], "--glow-fps") && i + 1 < argc) glowFps = atoi(argv[++i]);
		else if (!strcmp(argv[i], "--no-effects")) effects = 0;
		else if (!strcmp(argv[i], "--scroll") && i + 1 < argc) scrollY = atof(argv[++i]);
	}
	if (shot) cont = 1; // a waiting loop would block forever on a window nobody touches
	if (!apiAddr) { fprintf(stderr, "need --api host:port\n"); return 2; }
	fetch_all();
	char *vj = NULL;
	for (int off = 0; off < 140 && nitems < 140; off += 100) {
		char path[64];
		snprintf(path, sizeof path, "/api/vault?limit=100&offset=%d", off);
		vj = http_get(apiAddr, path);
		if (!vj) break;
		parse_vault(vj); free(vj);
	}
	if (!hero.ok || !nitems) { fprintf(stderr, "API fetch failed (hero ok=%d items=%d)\n", hero.ok, nitems); return 3; }
	double tApi = mono();

	SetConfigFlags(FLAG_VSYNC_HINT | FLAG_WINDOW_HIGHDPI);
	SetTraceLogLevel(LOG_WARNING);
	InitWindow(W, H, "d.idle raylib spike");
	printf("GL vendor=%s renderer=%s version=%s\n", glGetString(0x1F00), glGetString(0x1F01), glGetString(0x1F02));
	Vector2 dpi = GetWindowScaleDPI();
	S = offscreen ? offscreen : dpi.x;
	printf("WINDOW screen=%dx%d render=%dx%d dpi=%.1f scale=%.1f monitor_hz=%d focused=%d\n", GetScreenWidth(), GetScreenHeight(), GetRenderWidth(), GetRenderHeight(), dpi.x, S, GetMonitorRefreshRate(GetCurrentMonitor()), IsWindowFocused());
	Image wi = GenImageColor(4, 4, WHITE);
	white = LoadTextureFromImage(wi); UnloadImage(wi);
	psh = LoadShader(NULL, "panel.fs");
	uSz = GetShaderLocation(psh, "sz"); uPad = GetShaderLocation(psh, "pad"); uRad = GetShaderLocation(psh, "rad"); uBw = GetShaderLocation(psh, "bw");
	uTint = GetShaderLocation(psh, "tint"); uGlow = GetShaderLocation(psh, "glow"); uShadow = GetShaderLocation(psh, "shadow"); uTm = GetShaderLocation(psh, "tm");
	uTop = GetShaderLocation(psh, "ctop"); uBot = GetShaderLocation(psh, "cbot"); uBor = GetShaderLocation(psh, "cborder"); uGlc = GetShaderLocation(psh, "cglow");
	if (psh.id == 0 || uSz < 0) { fprintf(stderr, "shader failed\n"); return 4; }
	static const int sizes[3][8] = {{11, 12, 13, 14, 15, 0, 0, 0}, {10, 11, 13, 14, 15, 17, 0, 0}, {13, 14, 17, 18, 22, 30, 0, 0}};
	for (int f = 0; f < 3; f++) for (int k = 0; k < 8 && sizes[f][k]; k++) F(f, sizes[f][k]);
	double tFonts = mono();
	pthread_t th;
	pthread_create(&th, NULL, sse_thread, NULL);
	if (!cont) EnableEventWaiting();

	RenderTexture2D rt = {0};
	if (offscreen) rt = LoadRenderTexture(W * offscreen, H * offscreen);
	double frames[4096], cpu[4096];
	int nf = 0, first = 1, framesDrawn = 0;
	double last = mono(), tStart = mono(), rssNext = 0;
	double cpu0 = cpu_s(), scrollT0 = 0;
	int benchScroll = bench && !strcmp(bench, "scroll");
	if (benchScroll) { view = 1; cont = 1; DisableEventWaiting(); }
	if (idleSec > 0) printf("IDLE_BEGIN view=%d cont=%d effects=%d\n", view, cont, effects);
	for (;;) {
		double fs = mono();
		if (WindowShouldClose()) break;
		double now = mono() - tStart;
		if (quitMs && now * 1000 > quitMs) break;
		// scripted scroll: linear over 5 s after a 1 s settle
		if (benchScroll) {
			if (now > 1 && !scrollT0) scrollT0 = now;
			if (scrollT0) {
				double p = (now - scrollT0) / 5.0;
				if (p >= 1) break;
				scrollY = (float)(p * maxScroll());
			}
		}
		float wheel = GetMouseWheelMove();
		if (wheel != 0 && !benchScroll) scrollY -= wheel * 60;
		scrollY = fmaxf(0, fminf(maxScroll(), scrollY));
		Vector2 m = haveMouseOv ? mouseOv : GetMousePosition();
		int hc = view == 1 ? cell_at(m.x, m.y) : -1;
		if (hc != hoverCell) { hoverCell = hc; hoverSince = mono() - (shot ? 1 : 0); }
		if (IsMouseButtonPressed(MOUSE_LEFT_BUTTON) && m.y < 59) view = m.x < 228 ? 0 : m.x < 296 ? 1 : 2;
		int focused = IsWindowFocused();
		int animating = effects && focused && hoverCell >= 0 && view == 1; // glow runs only on the hovered cell and tooltip, and only while focused
		if (shot) gT = 0.5; // fixed halo phase so two renders can be compared
		else if (animating) gT += GetFrameTime();
		if (!cont) { if (animating || (hoverCell >= 0 && mono() - hoverSince < 0.45)) DisableEventWaiting(); else EnableEventWaiting(); }
		if (glowFps) SetTargetFPS(animating ? glowFps : 0); // cap the halo animation; 0 = vsync only
		Hero h;
		pthread_mutex_lock(&heroMu); h = hero; pthread_mutex_unlock(&heroMu);
		if (offscreen) { BeginTextureMode(rt); rlPushMatrix(); rlScalef(S, S, 1); draw_ui(&h); rlPopMatrix(); EndTextureMode(); BeginDrawing(); ClearBackground(BG); DrawTexturePro(rt.texture, (Rectangle){0, 0, rt.texture.width, -rt.texture.height}, (Rectangle){0, 0, W, H}, (Vector2){0, 0}, 0, WHITE); }
		else { BeginDrawing(); draw_ui(&h); }
		framesDrawn++;
		if (shot && framesDrawn == 4) {
			Image im;
			rlDrawRenderBatchActive(); // pending quads must reach the framebuffer before it is read back
			if (offscreen) { im = LoadImageFromTexture(rt.texture); ImageFlipVertical(&im); }
			else im = LoadImageFromScreen();
			ExportImage(im, shot);
			printf("SHOT %s %dx%d\n", shot, im.width, im.height);
			UnloadImage(im);
		}
		double fe = mono();
		EndDrawing();
		double ne = mono();
		if (first) { printf("FIRSTPAINT main_to_first_present_ms=%.1f api_ms=%.1f fonts_shader_ms=%.1f\n", (ne - t0) * 1000, (tApi - t0) * 1000, (tFonts - tApi) * 1000); first = 0; printf("RSS first %ld kB\n", rss_kb()); }
		if (nf < 4096 && benchScroll && scrollT0) { frames[nf] = ne - last; cpu[nf] = fe - fs; nf++; }
		last = ne;
		if (shot && framesDrawn >= 6) break;
		if (idleSec > 0) {
			if (now >= rssNext) { printf("RSS t=%.0fs %ld kB sse=%d frames=%d focused=%d cpu_s=%.3f\n", now, rss_kb(), atomic_load(&sseCount), framesDrawn, IsWindowFocused(), cpu_s() - cpu0); rssNext += 5; }
			if (now >= idleSec) break;
		}
	}
	if (benchScroll && nf > 10) {
		double b[4096], c[4096];
		memcpy(b, frames, nf * sizeof(double)); memcpy(c, cpu, nf * sizeof(double));
		int over = 0; for (int i = 0; i < nf; i++) over += frames[i] > 1.0 / 60 * 1.01 && frames[i] > 0.0167;
		printf("SCROLL frames=%d interval_p50_ms=%.2f p95_ms=%.2f max_ms=%.2f cpu_build_p50_ms=%.2f p95_ms=%.2f over_16.7ms=%d\n", nf, pct(b, nf, .5), pct(b, nf, .95), pct(b, nf, 1.0), pct(c, nf, .5), pct(c, nf, .95), over);
		printf("RSS after_scroll %ld kB\n", rss_kb());
	}
	printf("CPU total_s=%.3f over %.1f s, frames drawn=%d, sse_events=%d\n", cpu_s() - cpu0, mono() - tStart, framesDrawn, atomic_load(&sseCount));
	CloseWindow();
	return 0;
}
