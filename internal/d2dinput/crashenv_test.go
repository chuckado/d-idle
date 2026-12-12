package d2dinput

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestScrubCrashEnv(t *testing.T) {
	in := []string{"PATH=/bin", "SENTRY_DSN=x", "sentry_release=1", "SENTRY_=", "D2D_CRASH_NOTES=n", "D2D_BIN=/d2d", "NOSENTRY_X=1"}
	got := strings.Join(ScrubCrashEnv(in), " ")
	if got != "PATH=/bin D2D_BIN=/d2d NOSENTRY_X=1" {
		t.Fatalf("got %q", got)
	}
}

// The real child environment: SENTRY_DSN in the test process (the player's shell) must not reach d2d.
func TestStartScrubsSentryEnv(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("no python3")
	}
	t.Setenv("SENTRY_DSN", "dsn-value")
	t.Setenv("SENTRY_ENVIRONMENT", "dev")
	t.Setenv("D2D_CRASH_NOTES", "notes")
	dir := t.TempDir()
	fake := strings.Replace(fakeD2D, "open(sock + \".args\"",
		"open(sock + \".env\", \"w\").write(\"\\n\".join(k + \"=\" + v for k, v in os.environ.items()))\nopen(sock + \".args\"", 1)
	bin := dir + "/d2d"
	if err := os.WriteFile(bin, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	p := &Process{Bin: bin, Sock: dir + "/s.sock"}
	if err := p.Start(context.Background(), Spec{Name: "a", Class: 1}); err != nil {
		t.Fatal(err)
	}
	defer p.Stop()
	env, err := os.ReadFile(dir + "/s.sock.env")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(env), "PATH=") {
		t.Fatalf("fake did not dump the env: %q", env)
	}
	for _, bad := range []string{"SENTRY_", "D2D_CRASH_NOTES"} {
		if strings.Contains(string(env), bad) {
			t.Errorf("d2d child env carries %s:\n%s", bad, env)
		}
	}
}
