package main

import (
	"d2lod-bot/internal/apppreset"
	"d2lod-bot/internal/d2dinput"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"strings"
)

// Cmd is one child process of the bundle.
type Cmd struct {
	Name string // "d2dview" or "d2bot"; also the log file name
	Path string
	Args []string
	Env  []string // KEY=VALUE, the whole environment of the child
	// HardStop ends the child with a kill instead of the graceful signal: the tap holds no state, and on Windows a
	// console Break reaches every process of the console, so the tap must not take part in the graceful stop.
	HardStop bool
}

// Ports are the four loopback ports of one run (picked free at start; fixed 8891/8892 would collide on a desktop).
type Ports struct{ Watch, Answer, Tap, API int }

// PickPorts reserves four distinct free loopback ports. listen is net.Listen in production.
func PickPorts(listen func(network, addr string) (net.Listener, error)) (Ports, error) {
	var ls []net.Listener
	defer func() {
		for _, l := range ls {
			l.Close()
		}
	}()
	var p [4]int
	for i := range p {
		l, err := listen("tcp", "127.0.0.1:0")
		if err != nil {
			return Ports{}, fmt.Errorf("no free local port: %w", err)
		}
		ls = append(ls, l)
		p[i] = l.Addr().(*net.TCPAddr).Port
	}
	return Ports{p[0], p[1], p[2], p[3]}, nil
}

// Loopback reports whether addr (host:port) can only be reached from this computer. A name other than localhost is
// not trusted: it could resolve anywhere.
func Loopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// maxSockPath keeps the control socket path below sun_path (108 on Linux, 104 on macOS) with room for the ".ctl"
// suffix of the tap's socket; d2d and the tap refuse longer paths (V research doc section 5, devctl.cpp size check).
const maxSockPath = 96

// RunDir is the short private directory for the sockets and the tap's screenshots: $XDG_RUNTIME_DIR when set, else
// the temp dir (a short /tmp one when that path is too long), with a per-data-root suffix so two bundles do not share it.
func RunDir(getenv func(string) string, tmp string, uid int, dataRoot string) string {
	base := getenv("XDG_RUNTIME_DIR")
	switch {
	case base != "":
	case uid < 0: // Windows has no uid; %TEMP% is per user already
		base = tmp
	default:
		base = filepath.Join(tmp, "didle-"+strconv.Itoa(uid))
	}
	dir := filepath.Join(base, "didle-"+shortHash(dataRoot))
	// A long $XDG_RUNTIME_DIR or temp dir (a sandboxed TMPDIR, a deep macOS folder) would break the socket path limit:
	// use a short fixed one. The caller creates it 0700.
	if uid >= 0 && len(dir)+len("/d2d.sock.ctl") > maxSockPath {
		dir = filepath.Join("/tmp", "didle-"+strconv.Itoa(uid), "didle-"+shortHash(dataRoot))
	}
	return dir
}

func shortHash(s string) string { // FNV-1a, enough to tell data roots apart
	h := uint32(2166136261)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint32(s[i])) * 16777619
	}
	return fmt.Sprintf("%08x", h)
}

// PlanInput is everything BuildPlan needs; nothing here touches the machine.
type PlanInput struct {
	L        Layout
	Game     string // resolved game folder (the sub folder when the check found one)
	Set      Settings
	Saved    bool // the hero already has a save: load it instead of creating one
	Ports    Ports
	RunDir   string
	Token    string // tap token, new per start
	BaseEnv  []string
	Patch    string // downloaded patch installer to hand to d2d ("" = none), see patchwire.go
	Realtime bool   // d2d's clock; the product always plays in real time, lockstep is the lab
	// Bind is the address of the dashboard (and its answer route) when Set.Access is lan or tailscale (ResolveBind);
	// empty or ignored for loopback. WatchToken is the stored token an exposed dashboard requires (EnsureToken).
	Bind       string
	WatchToken string
}

// Plan is the resolved start: the two children, the sockets and the dashboard address.
type Plan struct {
	Tap, Bot  Cmd
	Sock, Ctl string
	Dashboard string // base URL (loopback unless access is lan or tailscale); the token is added by DashboardURL once d2bot has written it
	TokenFile string
	Base      []string // the inherited environment; Masked prints only what differs from it
}

// BuildPlan mirrors the bot mode of deploy/d2d-container/entrypoint.sh without a shell: the tap listens on the
// control socket the bot dials, and d2bot --managed starts d2d, saves and quits it. Every listen address is checked
// to be loopback; only the dashboard and its answer route may move, and only for access lan or tailscale (access.go).
func BuildPlan(in PlanInput) (Plan, error) {
	s, err := in.Set.Validate()
	if err != nil {
		return Plan{}, err
	}
	if !in.Saved && s.Class == nil {
		return Plan{}, errors.New("the hero has no save yet: pass --class with a class name such as Sorceress to create one")
	}
	p := in.Ports
	bind := "127.0.0.1"
	if Exposed(s.Access) {
		ip := net.ParseIP(in.Bind)
		if ip == nil || !(lanIP(ip) || tailscaleIP(ip)) {
			return Plan{}, fmt.Errorf("access %q needs a private or Tailscale address to listen on, got %q", s.Access, in.Bind)
		}
		if len(strings.TrimSpace(in.WatchToken)) < MinTokenLen {
			return Plan{}, fmt.Errorf("access %q needs an access token of at least %d characters and there is none; not starting", s.Access, MinTokenLen)
		}
		bind = in.Bind
	}
	for _, a := range []string{
		net.JoinHostPort("127.0.0.1", strconv.Itoa(p.Watch)), net.JoinHostPort("127.0.0.1", strconv.Itoa(p.Answer)),
		net.JoinHostPort("127.0.0.1", strconv.Itoa(p.Tap)), net.JoinHostPort("127.0.0.1", strconv.Itoa(p.API)),
	} {
		if !Loopback(a) || strings.HasSuffix(a, ":0") {
			return Plan{}, fmt.Errorf("internal: %s is not a usable loopback address", a)
		}
	}
	sock := filepath.Join(in.RunDir, "d2d.sock")
	ctl := sock + ".ctl" // full-access socket of the tap (d2d takes ONE client; the tap multiplexes)
	if len(ctl) > maxSockPath {
		return Plan{}, fmt.Errorf("the socket path %q is too long for the system (%d > %d characters); set XDG_RUNTIME_DIR to a shorter folder", ctl, len(ctl), maxSockPath)
	}
	watch := net.JoinHostPort(bind, strconv.Itoa(p.Watch))
	answer := net.JoinHostPort(bind, strconv.Itoa(p.Answer))
	tapAddr := "127.0.0.1:" + strconv.Itoa(p.Tap)
	api := "127.0.0.1:" + strconv.Itoa(p.API)
	token := filepath.Join(in.L.Data, "watch.token")
	origins := fmt.Sprintf("http://127.0.0.1:%d,http://localhost:%d", p.Watch, p.Watch)
	if bind != "127.0.0.1" {
		origins = "http://" + watch
	}
	class := "-1"
	if !in.Saved {
		class = strconv.Itoa(*s.Class)
	}

	env := d2dinput.ScrubCrashEnv(stripMeasured(in.BaseEnv))
	env = append(env,
		"D2BOT_DATA="+in.L.Data,
		// d2d honours this on every OS: saves in <data>/save, d2d.cfg and d2d.log beside it. Absolute, so the engine's
		// working directory does not matter. V (fork components/userdir/userdir.hpp, tag didle-line-20261201).
		"D2D_USER_DIR="+absPath(in.L.Data),
		// Read by d2bot to switch the dashboard to the bundle update adapter (internal/didleupdate); absent in the container.
		"DIDLE_BUNDLE_DIR="+absPath(in.L.Root), "DIDLE_DATA="+absPath(in.L.Data),
		"XDG_CONFIG_HOME="+filepath.Join(in.L.Data, "config"),
		"XDG_DATA_HOME="+filepath.Join(in.L.Data, "share"),
		"D2D_SOCK="+sock, "D2D_BIN="+in.L.Daemon, "D2D_DATA="+in.Game, "D2BOT_GAMEDIR="+in.Game,
		"D2BOT_LADDER=1", "D2BOT_WATCH=1", "D2BOT_WATCH_VIDEO=1", "D2BOT_WATCH_VIDEO_SOURCE=tap",
		"D2BOT_WATCH_ADDR="+watch, "D2BOT_WATCH_ANSWER_ADDR="+answer,
		"D2BOT_WATCH_ORIGIN="+origins, "D2BOT_WATCH_TOKEN_FILE="+token, "D2BOT_LADDER_STORE=shared",
		"D2BOT_SUPERVISE=1", // needed for Character Select switches (docs/charselect.md)
		"D2DVIEW_ADDR="+tapAddr, "D2BOT_WATCH_TAP_URL=http://"+tapAddr, "D2DVIEW_TOKEN="+in.Token,
		"SDL_VIDEODRIVER=dummy", "SDL_AUDIODRIVER=dummy", // headless engine; U: not yet run without the container's setup
	)
	if in.Patch != "" {
		env = append(env, PatchEnv+"="+in.Patch)
	}
	botEnv := env
	if botParentWatch != "" { // systems with no parent-death signal: the bot watches its parent (macOS)
		botEnv = append(append([]string(nil), env...), "DIDLE_PARENT_WATCH="+botParentWatch)
	}
	tapArgs := []string{"-addr", tapAddr, "-upstream", sock, "-bot-sock", ctl, "-shots", filepath.Join(in.RunDir, "shots"), "-jpeg",
		// Video: the tap's own default is -fps 6 on the screenshot verb, which stalls d2d's game thread per sample (docs/viewer-fps.md
		// section 1) and cannot reach the 12.5 fps minimum. -feed auto uses the fork's framefeed ring (the bundled d2d has the verb,
		// S: the line carries commit 80cc7adc); a d2d without it falls back to screenshots by itself. Both are idle while nobody watches.
		"-fps", TapFPS, "-feed", "auto",
		// 4x the encode cost (the default) is 44 ms for the stdlib JPEG at 11 ms, which keeps 25 fps out of reach; 2x leaves 22 ms
		// (V: docs/research/video-transport-spike-2026-12-13.md section 9).
		"-frame-backoff", TapBackoff}
	botArgs := []string{"--backend", "d2d", "--managed", "--addr", api, "--char", s.Name,
		"--d2d-dial", ctl, "--d2d-sock", sock, "--d2d-nice", "0", "--toggle", apppreset.Toggles,
		"--d2d-class", class, "--goals", s.Goals}
	// d.idle mode (user decision 2026-12-08): the bundle's table fragments go to d2bot, which hands them to d2d (--overlay-dir)
	// and reads its own tables through them. With the overlay on, d2bot's player preset also switches the knob
	// items.ladderRunewords on and adds d2d's --ladder-runewords from it: one route, no second switch here.
	if in.L.Overlay != "" {
		botArgs = append(botArgs, "--overlay-dir", absPath(in.L.Overlay))
	}
	// One argv word: d2bot splits it. User decision 2026-12-01: the item and vault verbs are on (without them the bot
	// logs "vault is inert"); 2026-12-08 adds --vault-pay and --read-combat (reads only); --lab-verbs is the lab's and is not shipped.
	d2dArgs := D2DArgs
	if !in.Realtime {
		d2dArgs = "--lockstep " + d2dArgs
	}
	botArgs = append(botArgs, "--d2d-args", d2dArgs)
	return Plan{
		Tap:       Cmd{Name: "d2dview", Path: in.L.Tap, Args: tapArgs, Env: append(append([]string(nil), env...), "D2DVIEW_IGNORE_BREAK=1", "D2DVIEW_PARENT_GRACE="+TapParentGrace), HardStop: true},
		Bot:       Cmd{Name: "d2bot", Path: in.L.Bot, Args: botArgs, Env: botEnv},
		Sock:      sock,
		Ctl:       ctl,
		Dashboard: "http://" + watch,
		TokenFile: token,
		Base:      in.BaseEnv,
	}, nil
}

// TapFPS is d2dview's frame target for the app (card viewerfps2): the game draws 25 fps in real time, the requirement is at
// least half of that. d2dview picks the nearest even divisor of d2d's draw rate and backs off by its own encode cost.
const TapFPS = "25"

// TapBackoff is d2dview's -frame-backoff for the app: the next frame waits at least this many times the last one's cost.
const TapBackoff = "2"

// D2DArgs are the flags the bundle starts d2d with (docs/standalone-bundle.md, Engine flags); the text lives in
// internal/apppreset so the effective-config tool reads the same copy.
const D2DArgs = apppreset.D2DArgs

// MeasuredEnv are the variables that mark a measured run. d2d and the bot silently refuse paygold and direct equip when
// one is set, so a stale value in the player's environment must not reach the children.
var MeasuredEnv = []string{"D2BOT_RUN", "D2D_MEASURED_RUN"}

// StaleMeasured returns the MeasuredEnv names set (non-empty) in env.
func StaleMeasured(env []string) []string {
	var out []string
	for _, n := range MeasuredEnv {
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, n+"="); ok && v != "" {
				out = append(out, n)
				break
			}
		}
	}
	return out
}

func stripMeasured(env []string) []string {
	var out []string
	for _, kv := range env {
		drop := false
		for _, n := range MeasuredEnv {
			if strings.HasPrefix(kv, n+"=") {
				drop = true
			}
		}
		if !drop {
			out = append(out, kv)
		}
	}
	return out
}

// DashboardURL is the page the app opens: the loopback address plus the token d2bot created in the token file (the
// owner is "logged in" by the URL, decision D6; the same /watch?t= form d2bot play prints). Without a token yet it
// returns the bare address.
func DashboardURL(base, token string) string {
	token = strings.TrimSpace(token)
	if token == "" {
		return base + "/watch"
	}
	return base + "/watch?t=" + token
}

// Masked is the plan as printable text with the tokens replaced (a dry run, support output). Of the environment it
// lists only the variables the launcher adds or changes, never the inherited ones.
func (p Plan) Masked() string {
	var b strings.Builder
	for _, c := range []Cmd{p.Tap, p.Bot} {
		fmt.Fprintf(&b, "%s %s\n", c.Path, strings.Join(c.Args, " "))
	}
	b.WriteString("environment the launcher adds or changes:\n")
	for _, kv := range p.addedEnv() {
		fmt.Fprintf(&b, "  %s=%s\n", kv[0], kv[1])
	}
	return b.String()
}

// addedEnv is the environment the launcher adds or changes, as {key, value} pairs with the tokens masked.
func (p Plan) addedEnv() [][2]string {
	inherited := map[string]bool{}
	for _, e := range p.Base {
		inherited[e] = true
	}
	var out [][2]string
	for _, e := range p.Bot.Env {
		if inherited[e] {
			continue
		}
		k, v, _ := strings.Cut(e, "=")
		if strings.Contains(k, "TOKEN") && !strings.HasSuffix(k, "TOKEN_FILE") {
			v = "***"
		}
		out = append(out, [2]string{k, v})
	}
	return out
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// TapParentGrace is how long a tap whose launcher died waits before it ends itself (Linux only, d2dview parentwatch.go):
// above the bot's worst-case save-and-quit (the 110 s default grace), which goes through the tap.
const TapParentGrace = "150s"
