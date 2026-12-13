package nav

import (
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

func TestNearWhoNamesAtMostThree(t *testing.T) {
	u := d2.Unit{Class: 7, X: 1, Y: 2}
	got := nearWho([]d2.Unit{u, u, u, u})
	if n := strings.Count(got, "class=7"); n != 3 || !strings.Contains(got, "at=1,2") {
		t.Fatalf("got %q", got)
	}
}
