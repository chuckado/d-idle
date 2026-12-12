package d2denv

import "testing"

func TestOkDifficulty(t *testing.T) {
	for _, d := range []string{"", "normal", "nightmare", "hell"} {
		if err := okDifficulty(d); err != nil {
			t.Errorf("%q: %v", d, err)
		}
	}
	if err := okDifficulty("insane"); err == nil {
		t.Error("unknown difficulty accepted")
	}
}
