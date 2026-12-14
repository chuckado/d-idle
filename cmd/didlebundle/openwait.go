package main

import (
	"context"
	"strings"
	"time"
)

// Every route that opens the dashboard (the launcher's --open, `didle open`, and the tray and menu bar actions,
// which all run `didle open`) goes through openWhenUp: the page opens only after the dashboard server answers HTTP.
// The token file appears before d2bot listens (a first run takes about two minutes), so "token present" is not
// "page loads"; a browser opened too early shows a failed load that only a manual refresh fixes.
// The first-run setup page does its own wait (webwizard.html polls the dashboard before it moves the tab).

// openWaitMax bounds the wait; after it the page is opened anyway.
const openWaitMax = 90 * time.Second

// waitDashboardUp polls base until it answers, ctx ends or openWaitMax passes. pace yields one wake-up per call.
func (d deps) waitDashboardUp(ctx context.Context, base string, pace func() <-chan time.Time) bool {
	up := d.Up
	if up == nil {
		up = dashboardUp
	}
	deadline := d.clock().Add(openWaitMax)
	for {
		if up(ctx, base) {
			return true
		}
		if !d.clock().Before(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-pace():
		}
	}
}

// openWhenUp opens url once base answers; false when the wait ran out (the page is opened anyway then).
func (d deps) openWhenUp(ctx context.Context, base, url string, pace func() <-chan time.Time) bool {
	return d.openAppWhenUp(ctx, base, "", url, pace)
}

// openAppWhenUp is openWhenUp that starts the bundled window first (uiapp.go) when tokenFile is given and the bundle has one.
func (d deps) openAppWhenUp(ctx context.Context, base, tokenFile, url string, pace func() <-chan time.Time) bool {
	ok := d.waitDashboardUp(ctx, base, pace)
	if ctx.Err() != nil {
		return false
	}
	if d.openUI(base, tokenFile) {
		return ok
	}
	if d.Open != nil {
		d.Open(d.browserTarget(url))
	}
	return ok
}

// browserTarget is what goes on the command line of the browser opener. A login URL carries the token, and an argv is
// readable by other accounts, so it becomes a local page that forwards to the URL; if that cannot be written, the bare
// address without the token (the 401 page then says how to log in).
func (d deps) browserTarget(url string) string {
	i := strings.Index(url, "?t=")
	if i < 0 {
		return url
	}
	if p, err := browserLoginPath(d, url); err == nil {
		return p
	}
	return url[:i]
}

// waitFor polls read until it returns a non-blank value, ctx ends, or openWaitMax passes on the launcher clock.
func (d deps) waitFor(ctx context.Context, read func() string) (string, bool) {
	deadline := d.clock().Add(openWaitMax)
	for {
		if t := strings.TrimSpace(read()); t != "" {
			return t, true
		}
		if !d.clock().Before(deadline) {
			return "", false
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-d.poll():
		}
	}
}
