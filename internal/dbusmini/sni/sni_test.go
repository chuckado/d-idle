package sni

import (
	"context"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/dbusmini"
	"d2lod-bot/internal/dbusmini/fakebus"
)

type fakeWatcher struct {
	c    *dbusmini.Conn
	mu   sync.Mutex
	regs []string
}

func newWatcher(t *testing.T, b *fakebus.Bus) *fakeWatcher {
	t.Helper()
	c, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	w := &fakeWatcher{c: c}
	c.Export(watcherPath, &dbusmini.Iface{Name: watcherName, Methods: map[string]dbusmini.Method{
		"RegisterStatusNotifierItem": {In: "s", Fn: func(a []any) ([]any, error) {
			w.mu.Lock()
			w.regs = append(w.regs, a[0].(string))
			w.mu.Unlock()
			return nil, nil
		}},
	}})
	if err := c.RequestName(watcherName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return w
}

func (w *fakeWatcher) count() int { w.mu.Lock(); defer w.mu.Unlock(); return len(w.regs) }

// registeredOnly reports whether the watcher got at least one registration and every one named name. More than one
// is legal: the NameOwnerChanged signal for the new watcher can arrive after the retry tick already registered, and
// the item then registers again (observed under load, the old "== 1" wait then never became true).
func (w *fakeWatcher) registeredOnly(name string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, r := range w.regs {
		if r != name {
			return false
		}
	}
	return len(w.regs) > 0
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for i := 0; i < 3000; i++ {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func start(t *testing.T, b *fakebus.Bus, cfg Config) (*Item, *dbusmini.Conn) {
	t.Helper()
	c, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Retry = 20 * time.Millisecond
	it := New(c, cfg)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); c.Close() })
	if err := it.Start(ctx); err != nil {
		t.Fatal(err)
	}
	cli, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cli.Close() })
	return it, cli
}

func call(t *testing.T, c *dbusmini.Conn, dest string, path dbusmini.ObjectPath, iface, member, sig string, args ...any) *dbusmini.Message {
	t.Helper()
	r, err := c.Call(context.Background(), dest, path, iface, member, sig, args...)
	if err != nil {
		t.Fatalf("%s: %v", member, err)
	}
	return r
}

func TestRegistersAndReregisters(t *testing.T) {
	b := fakebus.New()
	it, _ := start(t, b, Config{ID: "didle", Title: "d.idle"})
	time.Sleep(100 * time.Millisecond) // no watcher yet: nothing registered, nothing crashes
	if it.Registered() {
		t.Fatal("registered without a watcher")
	}
	w := newWatcher(t, b)
	waitFor(t, "registration after the watcher appeared", func() bool { return w.registeredOnly(it.ServiceName()) && it.Registered() })
	// the watcher goes away and a new one comes: the item registers again
	w.c.Close()
	waitFor(t, "the watcher to vanish", func() bool { return b.Owner(watcherName) == "" })
	w2 := newWatcher(t, b)
	waitFor(t, "re-registration", func() bool { return w2.registeredOnly(it.ServiceName()) })
}

func TestItemProperties(t *testing.T) {
	b := fakebus.New()
	it, cli := start(t, b, Config{ID: "didle", Title: "d.idle"})
	it.Update(State{Status: StatusActive, Icon: KindOK, Tip: "running"})
	get := func(p string) dbusmini.Variant {
		return call(t, cli, it.ServiceName(), itemPath, "org.freedesktop.DBus.Properties", "Get", "ss", itemIface, p).Body[0].(dbusmini.Variant)
	}
	if get("Category").Val != "ApplicationStatus" || get("Id").Val != "didle" || get("Status").Val != "Active" || get("ItemIsMenu").Val != false {
		t.Fatal("basic properties")
	}
	if get("Menu").Val != dbusmini.ObjectPath(menuPath) {
		t.Fatal("menu path")
	}
	pm := get("IconPixmap")
	if pm.Sig != "a(iiay)" {
		t.Fatal(pm.Sig)
	}
	list := pm.Val.([]any)
	if len(list) != 2 {
		t.Fatalf("want 22 and 44 pixmaps, got %d", len(list))
	}
	for i, n := range []int32{22, 44} {
		st := list[i].(dbusmini.Struct)
		data := st[2].([]byte)
		if st[0] != n || st[1] != n || len(data) != int(n*n*4) {
			t.Fatalf("pixmap %d: %v %v %d", i, st[0], st[1], len(data))
		}
		opaque := 0
		for p := 0; p < len(data); p += 4 {
			if data[p] > 0 {
				opaque++
			}
		}
		if opaque == 0 {
			t.Fatal("the scaled icon is empty")
		}
	}
	tip := get("ToolTip").Val.(dbusmini.Struct)
	if tip[2] != "d.idle" || tip[3] != "running" {
		t.Fatalf("tooltip %v", tip)
	}
}

func TestIconKindsDiffer(t *testing.T) {
	a, _ := Pixmaps(KindOK, false)
	b, _ := Pixmaps(KindError, false)
	c, _ := Pixmaps(KindIdle, false)
	m, _ := Pixmaps(KindOK, true)
	if string(a[0].Data) == string(b[0].Data) || string(a[0].Data) == string(c[0].Data) || string(a[0].Data) == string(m[0].Data) {
		t.Fatal("each kind needs its own look")
	}
}

func TestMenuLayoutAndClicks(t *testing.T) {
	b := fakebus.New()
	clicks := make(chan string, 4)
	act := make(chan struct{}, 1)
	shown := make(chan struct{}, 4)
	it, cli := start(t, b, Config{ID: "didle", Title: "d.idle", Click: func(k string) { clicks <- k }, Activate: func() { act <- struct{}{} }, Show: func() { shown <- struct{}{} }})
	got := make(chan *dbusmini.Message, 4)
	cli.OnSignal(func(m *dbusmini.Message) {
		if m.Member == "LayoutUpdated" {
			got <- m
		}
	})
	cli.AddMatch("type='signal'")
	it.Update(State{Status: StatusActive, Icon: KindOK, Menu: []MenuItem{
		{Key: "status", Label: "Running", Enabled: false},
		{Separator: true},
		{Key: "start", Label: "Start d.idle", Enabled: false},
		{Key: "stop", Label: "Stop d.idle", Enabled: true},
		{Key: "login", Label: "Start at login", Enabled: true, Toggle: true, Checked: true},
	}})
	select {
	case m := <-got:
		if m.Body[0] != uint32(1) {
			t.Fatalf("revision %v", m.Body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no LayoutUpdated")
	}
	r := call(t, cli, it.ServiceName(), menuPath, menuIface, "GetLayout", "iias", int32(0), int32(-1), []string{})
	rev, lay := r.Body[0].(uint32), r.Body[1].(dbusmini.Struct)
	if rev != 1 || lay[0] != int32(0) {
		t.Fatalf("root %v %v", rev, lay)
	}
	kids := lay[2].([]any)
	if len(kids) != 5 {
		t.Fatalf("%d children", len(kids))
	}
	k := func(i int) (int32, map[string]dbusmini.Variant) {
		st := kids[i].(dbusmini.Variant).Val.(dbusmini.Struct)
		return st[0].(int32), st[1].(map[string]dbusmini.Variant)
	}
	if id, p := k(0); id != 1 || p["label"].Val != "Running" || p["enabled"].Val != false {
		t.Fatalf("row 0 %v", p)
	}
	if _, p := k(1); p["type"].Val != "separator" {
		t.Fatalf("row 1 %v", p)
	}
	if _, p := k(4); p["toggle-type"].Val != "checkmark" || p["toggle-state"].Val != int32(1) {
		t.Fatalf("row 4 %v", p)
	}
	gp := call(t, cli, it.ServiceName(), menuPath, menuIface, "GetGroupProperties", "aias", []int32{4}, []string{"label"}).Body[0].([]any)
	if len(gp) != 1 || gp[0].(dbusmini.Struct)[1].(map[string]dbusmini.Variant)["label"].Val != "Stop d.idle" {
		t.Fatalf("group %v", gp)
	}
	if call(t, cli, it.ServiceName(), menuPath, menuIface, "AboutToShow", "i", int32(0)).Body[0] != false {
		t.Fatal("about to show")
	}
	select {
	case <-shown:
	case <-time.After(5 * time.Second):
		t.Fatal("Show callback")
	}
	// a click on an enabled row reaches the callback, on a disabled row it does not
	call(t, cli, it.ServiceName(), menuPath, menuIface, "Event", "isvu", int32(3), "clicked", dbusmini.Variant{Sig: "i", Val: int32(0)}, uint32(0))
	call(t, cli, it.ServiceName(), menuPath, menuIface, "Event", "isvu", int32(4), "clicked", dbusmini.Variant{Sig: "i", Val: int32(0)}, uint32(0))
	select {
	case key := <-clicks:
		if key != "stop" {
			t.Fatalf("clicked %q", key)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no click")
	}
	select {
	case key := <-clicks:
		t.Fatalf("a disabled row clicked: %q", key)
	case <-time.After(100 * time.Millisecond):
	}
	// the same menu again changes nothing; a changed row moves the revision
	it.Update(State{Status: StatusActive, Icon: KindOK, Menu: it.menu.items})
	it.Update(State{Status: StatusActive, Icon: KindOK, Menu: []MenuItem{{Key: "x", Label: "X", Enabled: true}}})
	select {
	case m := <-got:
		if m.Body[0] != uint32(2) {
			t.Fatalf("revision %v", m.Body)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no second LayoutUpdated")
	}
	// left click
	call(t, cli, it.ServiceName(), itemPath, itemIface, "Activate", "ii", int32(1), int32(2))
	select {
	case <-act:
	case <-time.After(5 * time.Second):
		t.Fatal("Activate")
	}
	if _, err := cli.Call(context.Background(), it.ServiceName(), menuPath, menuIface, "Event", "isvu", int32(99), "clicked", dbusmini.Variant{Sig: "i", Val: int32(0)}, uint32(0)); err == nil {
		t.Fatal("an unknown row is an error")
	}
}
