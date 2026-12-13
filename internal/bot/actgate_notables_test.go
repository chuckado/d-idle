package bot

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"d2lod-bot/internal/d2"
)

// The act gate reads the hero on every board assessment; with no gear tables (a fake boot, CI without game data) twoWeapons
// must answer false instead of panicking in the gear lookups (main CI red at ce2668dc4: 6 panics within 1h on a fake boot).
// The gear tables load once per process, so the check runs in a child process with an empty tables dir and no data dir.
func TestTwoWeaponsWithoutGearTables(t *testing.T) {
	if os.Getenv("D2BOT_TWOWEAPONS_CHILD") == "1" {
		for _, class := range []d2.Class{d2.Barbarian, d2.Paladin} {
			g, _, _ := smBoardRig(t, class, nil)
			rt := &boardRT{r: g.r}
			s, _ := g.w.snapshot()
			if rt.twoWeapons(s) {
				t.Fatalf("%s: two weapons reported with no gear tables", class)
			}
		}
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestTwoWeaponsWithoutGearTables$", "-test.count=1")
	env := []string{"D2BOT_TWOWEAPONS_CHILD=1", "D2_TABLES_DIR=" + t.TempDir()}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "D2_DATA_DIR=") && !strings.HasPrefix(kv, "D2_TABLES_DIR=") {
			env = append(env, kv)
		}
	}
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child: %v\n%s", err, out)
	}
}
