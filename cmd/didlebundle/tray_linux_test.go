//go:build linux

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"d2lod-bot/internal/dbusmini"
	"d2lod-bot/internal/dbusmini/fakebus"
)

func TestGraphicalSessionAndWanted(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if graphicalSession(env(nil)) || !graphicalSession(env(map[string]string{"DISPLAY": ":0"})) || !graphicalSession(env(map[string]string{"WAYLAND_DISPLAY": "w"})) {
		t.Error("graphicalSession")
	}
	bus := map[string]string{"DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"}
	if trayWanted(deps{Getenv: env(bus)}, "linux") {
		t.Error("a bus without a display is a server")
	}
	if trayWanted(deps{Getenv: env(map[string]string{"DISPLAY": ":0"}), UID: 99999999}, "linux") {
		t.Error("a display without a bus is not enough")
	}
	both := map[string]string{"DISPLAY": ":0", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"}
	if !trayWanted(deps{Getenv: env(both)}, "linux") || !trayWanted(deps{}, "windows") || !trayWanted(deps{}, "darwin") {
		t.Error("trayWanted")
	}
}

// A headless machine (no display, or no bus): the tray process exits at once, cleanly, writing nothing.
func TestTrayRunIsSilentWhenHeadless(t *testing.T) {
	for _, env := range []map[string]string{nil, {"DISPLAY": ":0", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/nonexistent/bus"}, {"DBUS_SESSION_BUS_ADDRESS": "unix:path=/x"}} {
		d, data, _ := bgDeps(t)
		d.Getenv = func(k string) string { return env[k] }
		d, out, errw := sub(d)
		rc := cmdTray(context.Background(), d, data, 0, []string{"run"})
		if rc != exitOK || out.Len() != 0 || errw.Len() != 0 {
			t.Errorf("env %v: rc %d out %q err %q", env, rc, out, errw)
		}
	}
}

// The whole tray against an in-process bus: it registers with a watcher, shows the model as a dbusmenu, a click on Stop
// writes the stop request, a second tray for the same folder yields, and Quit d.idle stops d.idle and ends the process.
func TestTrayRunEndToEnd(t *testing.T) {
	d, data, sp := bgDeps(t)
	d.PidAlive = func(p int) bool { // the fake launcher goes away once a stop is requested
		_, err := os.Stat(filepath.Join(data, stopRequestFile))
		return p == 4242 && err != nil
	}
	_, _ = sp.spawn("x", nil, "")
	dir, err := os.MkdirTemp("/tmp", "dbt") // short base: unix socket paths are limited to about 100 bytes
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	b := fakebus.New()
	l, err := b.ListenUnix(filepath.Join(dir, "bus"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	addr := "unix:path=" + filepath.Join(dir, "bus")
	d.Getenv = func(k string) string {
		return map[string]string{"DISPLAY": ":0", "DBUS_SESSION_BUS_ADDRESS": addr, "XDG_CONFIG_HOME": filepath.Join(dir, "cfg")}[k]
	}
	d.GOOS = "linux"
	d.Home = dir
	var omu sync.Mutex
	var opened []string
	d.Open = func(u string) { omu.Lock(); opened = append(opened, u); omu.Unlock() }

	wc, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	defer wc.Close()
	regs := make(chan string, 4)
	wc.Export("/StatusNotifierWatcher", &dbusmini.Iface{Name: "org.kde.StatusNotifierWatcher", Methods: map[string]dbusmini.Method{
		"RegisterStatusNotifierItem": {In: "s", Fn: func(a []any) ([]any, error) { regs <- a[0].(string); return nil, nil }},
	}})
	if err := wc.RequestName("org.kde.StatusNotifierWatcher"); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	app := &trayApp{D: d, Data: data, Grace: 1, Persist: true}
	done := make(chan error, 1)
	go func() { done <- runTrayUI(ctx, app) }()
	var svc string
	select {
	case svc = <-regs:
	case <-time.After(10 * time.Second):
		t.Fatal("the tray never registered")
	}
	cli, err := dbusmini.NewConn(b.Pipe(), 1000)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	var layout dbusmini.Struct
	waitFor(t, func() bool {
		r, err := cli.Call(ctx, svc, "/MenuBar", "com.canonical.dbusmenu", "GetLayout", "iias", int32(0), int32(1), []string{})
		if err != nil {
			return false
		}
		layout = r.Body[1].(dbusmini.Struct)
		return len(layout[2].([]any)) > 0
	})
	labels := map[string]int32{}
	for i, k := range layout[2].([]any) {
		p := k.(dbusmini.Variant).Val.(dbusmini.Struct)[1].(map[string]dbusmini.Variant)
		if l, ok := p["label"]; ok {
			labels[l.Val.(string)] = int32(i + 1)
		}
	}
	for _, want := range []string{"Start d.idle", "Stop d.idle (saves the hero first)", "Open the dashboard", "Open the logs folder", "Start at login", "Quit d.idle"} {
		if labels[want] == 0 {
			t.Errorf("missing row %q in %v", want, labels)
		}
	}
	click := func(label string) {
		if _, err := cli.Call(ctx, svc, "/MenuBar", "com.canonical.dbusmenu", "Event", "isvu", labels[label], "clicked", dbusmini.Variant{Sig: "i", Val: int32(0)}, uint32(0)); err != nil {
			t.Fatal(err)
		}
	}
	click("Open the logs folder")
	waitFor(t, func() bool {
		omu.Lock()
		defer omu.Unlock()
		return len(opened) == 1 && strings.HasSuffix(opened[0], "logs")
	})
	click("Start at login")
	waitFor(t, func() bool { return d.autostartInfo(data).On })
	click("Stop d.idle (saves the hero first)")
	waitFor(t, func() bool { _, err := os.Stat(filepath.Join(data, stopRequestFile)); return err == nil })

	// a second tray on the same folder gives way at once
	second := make(chan error, 1)
	go func() { second <- runTrayUI(ctx, &trayApp{D: d, Data: data, Persist: true}) }()
	select {
	case err := <-second:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second tray did not yield")
	}
	click("Quit d.idle")
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Quit did not end the tray")
	}
}
