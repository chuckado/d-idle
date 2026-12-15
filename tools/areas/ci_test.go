package areas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The area job exists in the CI workflow, calls the area script and cannot
// turn a run red: it is non-blocking until the pilot record says otherwise.
func TestAreaJobIsInCIAndNonBlocking(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "\n  area-tests:\n")
	if i < 0 {
		t.Fatal("ci.yml has no job area-tests")
	}
	job := s[i+1:]
	if j := strings.Index(job[len("  area-tests:\n"):], "\n  release:"); j >= 0 {
		job = job[:len("  area-tests:\n")+j]
	}
	if !strings.Contains(job, "continue-on-error: true") {
		t.Error("job area-tests is not continue-on-error: it must stay non-blocking during the pilot")
	}
	if !strings.Contains(job, "run: tools/areas/ci.sh") {
		t.Error("job area-tests does not run tools/areas/ci.sh")
	}
	for _, need := range []string{"needs: [checks, test, area-tests]", "needs: [area-tests"} {
		if strings.Contains(s, need) {
			t.Errorf("another job needs area-tests (%q): that would make it blocking", need)
		}
	}
	if st, err := os.Stat(filepath.Join(root(t), "tools", "areas", "ci.sh")); err != nil || st.Mode()&0o111 == 0 {
		t.Errorf("tools/areas/ci.sh is missing or not executable: %v", err)
	}
}
