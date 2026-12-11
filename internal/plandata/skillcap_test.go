package plandata

import "testing"

func TestSkillCapClvl(t *testing.T) {
	for _, c := range []struct{ req, n, want int }{{12, 1, 12}, {12, 2, 13}, {12, 19, 30}, {1, 20, 20}, {6, 0, 6}} {
		if got := SkillCapClvl(c.req, c.n); got != c.want {
			t.Errorf("SkillCapClvl(%d,%d) = %d, want %d", c.req, c.n, got, c.want)
		}
	}
}
