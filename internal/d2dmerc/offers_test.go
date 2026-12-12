package d2dmerc

import (
	"bufio"
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"d2lod-bot/internal/d2dctl"
	"d2lod-bot/internal/merc"
)

// fixtureMenu reads testdata/menu_hire.txt: the verb's own line format. Its rows are partly derived from the
// formatter text, not captured live (U, see the file header).
func fixtureMenu(t *testing.T) []d2dctl.MenuLine {
	t.Helper()
	f, err := os.Open("testdata/menu_hire.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []d2dctl.MenuLine
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
			ml, err := d2dctl.ParseMenuLine(l)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, ml)
		}
	}
	return out
}

func readerOver(lines []d2dctl.MenuLine) *Reader {
	return &Reader{Menu: func(context.Context) ([]d2dctl.MenuLine, error) { return lines, nil }}
}

// The parse is class independent; the two contexts differ in the hirer (Kashya for the Sorceress, Greiz for the
// Paladin in the Act 2 route) and the purse, which decides what the policy can pay.
func TestOffersParsesBothClassContexts(t *testing.T) {
	for _, c := range []struct {
		class  string
		gold   int
		afford []string
	}{
		{"Sorceress", 200, []string{"Aliza", "Amplisa"}},
		{"Paladin", 5000, []string{"Aliza", "Amplisa", "Greiz"}},
	} {
		t.Run(c.class, func(t *testing.T) {
			got, err := readerOver(fixtureMenu(t)).Offers()
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 3 || got[0].Name != "Aliza" || got[0].Level != 5 || got[0].Price != 130 || got[0].Row != 0 ||
				got[2].Name != "Greiz" || got[2].Level != 9 || got[2].Price != 350 || got[2].Row != 2 {
				t.Fatalf("offers = %+v", got)
			}
			var names []string
			for _, o := range Affordable(got, c.gold) {
				names = append(names, o.Name)
			}
			if strings.Join(names, ",") != strings.Join(c.afford, ",") {
				t.Fatalf("%s with %d gold affords %v, want %v", c.class, c.gold, names, c.afford)
			}
		})
	}
}

func TestAffordableBoundary(t *testing.T) {
	offers := []merc.HireOffer{{Price: 350}, {Row: 1, Price: 351}}
	if got := Affordable(offers, 350); len(got) != 1 || got[0].Price != 350 {
		t.Fatalf("350 gold: %+v", got)
	}
	if got := Affordable(offers, 0); len(got) != 0 {
		t.Fatalf("0 gold: %+v", got)
	}
}

func TestOffersFailsClosedNamingTheLine(t *testing.T) {
	for _, bad := range []string{
		"Aliza - Lvl: 5  Life: 63 300 100",                     // short row
		"Aliza - Lvl: x  Life: 63  Def: 31  Cost: 130 300 100", // not a number
		"Aliza - Lvl: 5  Life: 63  Def: 31  Cost: 130  Aura: Might 300 100",
	} {
		ml, err := d2dctl.ParseMenuLine(bad)
		if err != nil {
			t.Fatal(err)
		}
		_, err = readerOver([]d2dctl.MenuLine{ml}).Offers()
		if err == nil || errors.Is(err, ErrNoOffers) || !strings.Contains(err.Error(), "Lvl:") {
			t.Fatalf("%q: err = %v, want an error naming the line", bad, err)
		}
	}
}

func TestOffersNoRowsAndSourceErrors(t *testing.T) {
	title, _ := d2dctl.ParseMenuLine("Kashya 300 120")
	if _, err := readerOver([]d2dctl.MenuLine{title}).Offers(); !errors.Is(err, ErrNoOffers) {
		t.Fatalf("no rows: %v", err)
	}
	boom := errors.New("boom")
	r := &Reader{Menu: func(context.Context) ([]d2dctl.MenuLine, error) { return nil, boom }}
	if _, err := r.Offers(); !errors.Is(err, boom) {
		t.Fatalf("source error: %v", err)
	}
}
