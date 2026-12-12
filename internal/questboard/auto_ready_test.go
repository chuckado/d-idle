package questboard

import (
	"strings"
	"testing"
	"time"
)

// The act boss quest (autoStart ready): no opt-in, the readiness word and the retry rule decide (user decision 2026-12-02).

const (
	sisters = "sisters_to_the_slaughter"
	andy    = "andariel"
)

func newReadyRig(t *testing.T, class string, clvl int) *autoRig {
	t.Helper()
	a := newAutoRig(t, class, clvl, opts(0))
	st, err := Open(a.b, a.dir, a.hero)
	if err != nil {
		t.Fatal(err)
	}
	st.now = a.c.Now
	a.x = NewExec(a.b, st, a.env, a.f, Options{Enabled: true, SM: true, Now: a.c.Now, Auto: a.o})
	return a
}

func TestReadyBossStartsWithoutOptInOnlyWhenSafe(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 6)
			a.c.add(time.Hour)
			if act := a.tickAuto(calm); act.Kind != AutoNone {
				t.Fatalf("clvl 6 must not start her: %+v", act)
			}
			a.f.Level = 20
			in := AutoInput{Calm: true, Level: 20, Torso: true}
			if act := a.tickAuto(in); act.Kind != AutoStarted || act.Quest != sisters || act.Chunk != andy {
				t.Fatalf("clvl 20: %+v", act)
			}
			if p := a.plan(); len(p.Tries) != 1 || p.Tries[0].Level != 20 || !p.Tries[0].Torso {
				t.Fatalf("ledger %+v", p.Tries)
			}
		})
	}
}

func TestRetryWhy(t *testing.T) {
	q, err := mustBoard(t).Quest(sisters)
	if err != nil || q.AutoRetry == nil {
		t.Fatalf("quest %v %+v", err, q.AutoRetry)
	}
	at := func(n int, lvl int, torso bool) Plan {
		var p Plan
		for i := 0; i < n; i++ {
			p.Tries = append(p.Tries, Try{Quest: sisters, Chunk: andy, Diff: "normal", Level: lvl, Torso: torso})
		}
		return p
	}
	cases := []struct {
		name string
		p    Plan
		in   AutoInput
		want string // "" = may go, else a substring
	}{
		{"first", Plan{}, AutoInput{Level: 15}, ""},
		{"same state", at(1, 15, true), AutoInput{Level: 15, Torso: true}, "waits for"},
		// card deathrules (owner decision 2026-12-11, R5): one level gained is a changed state (it was two); the cap of 3 stays
		{"one level", at(1, 15, true), AutoInput{Level: 16, Torso: true}, ""},
		{"two levels", at(1, 15, true), AutoInput{Level: 17, Torso: true}, ""},
		{"torso filled", at(1, 15, false), AutoInput{Level: 15, Torso: true}, ""},
		{"merc back", at(1, 15, true), AutoInput{Level: 15, Torso: true, Merc: true}, ""},
		{"cap", at(3, 10, false), AutoInput{Level: 40, Torso: true, Merc: true}, "boss_failed"},
	}
	for _, c := range cases {
		got := retryWhy(c.p, q, andy, "normal", c.in)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// Two deaths park the chunk; it lifts only after a changed state and stops for good at the cap, in two builds.
func TestReadyBossRetryLedger(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			lvl := 20
			start := func() {
				t.Helper()
				a.c.add(2 * time.Hour) // past the gap between auto-starts
				if act := a.tickAuto(AutoInput{Calm: true, Level: lvl, Torso: true}); act.Kind != AutoStarted {
					t.Fatalf("start at %d: %+v", lvl, act)
				}
			}
			dieTwice := func() {
				t.Helper()
				d := a.next()
				if d.Kind != DecRun {
					t.Fatalf("not running: %+v", d)
				}
				a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
				a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
				if d := a.next(); d.Kind != DecBlocked {
					t.Fatalf("not parked: %+v", d)
				}
			}
			start()
			dieTwice()
			in := AutoInput{Calm: true, Level: lvl, Torso: true}
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("same state must stay parked: %+v", d)
			}
			lvl += 2
			in.Level = lvl
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecRun {
				t.Fatalf("changed state must retry: %+v", d)
			}
			if n := len(a.plan().Tries); n != 2 {
				t.Fatalf("tries %d", n)
			}
			dieTwice()
			lvl += 2
			in.Level = lvl
			a.tickAuto(in)
			dieTwice() // third attempt
			lvl += 10
			in.Level = lvl
			a.tickAuto(in)
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("the cap must keep it parked: %+v", d)
			}
			failed := 0
			for _, ev := range a.plan().AutoLog {
				if ev.Kind == EvBossFailed {
					failed++
				}
			}
			if n := len(a.plan().Tries); n != 3 || failed != 1 {
				t.Fatalf("tries %d, bossFailed events %d", n, failed)
			}
		})
	}
}

func TestReadyQuestNeedsRetryData(t *testing.T) {
	b := mustBoard(t)
	q, _ := b.Quest(sisters)
	q.AutoRetry = nil
	if err := b.validateQuest(q); err == nil || !strings.Contains(err.Error(), "autoRetry") {
		t.Errorf("ready without a rule: %v", err)
	}
	q, _ = b.Quest(sisters)
	q.AutoStart = "never"
	if err := b.validateQuest(q); err == nil || !strings.Contains(err.Error(), "autoRetry") {
		t.Errorf("a rule without ready: %v", err)
	}
}

// Card navfix: three identical "no exit to that level" tries park the boss chunk as no_exit; nothing was fought, so the
// boss retry rule (+2 levels) must not be the only way back. The pause policy lifts it on a timer (resume.json row
// no_exit), a bounded number of times, in two builds. A death park of the same boss still waits for the retry rule.
func TestReadyBossNoExitParkRetriesOnATimer(t *testing.T) {
	for _, tc := range []struct{ code, why string }{
		{CodeNoExit, "exit to Barracks: nav: no exit to that level: level 28 from 27"},
		// card navsweep: seed 104, Jail Level 2 to Jail Level 3 parked the Andariel chunk as no_path (cause=cut_off)
		{CodeNoPath, "exit to Jail Level 3: nav: no path: gate to level 31 is on the map but not reachable from {115 75} (cause=cut_off, no way out found)"},
	} {
		tc := tc
		t.Run(tc.code, func(t *testing.T) { readyBossWorldPark(t, tc.code, tc.why) })
	}
}

func readyBossWorldPark(t *testing.T, code, why string) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			p, err := LoadResume()
			if err != nil {
				t.Fatal(err)
			}
			a.x.SetResume(ResumeOptions{Enabled: true, Policy: p})
			a.c.add(2 * time.Hour)
			in := AutoInput{Calm: true, Level: 20, Torso: true}
			if act := a.tickAuto(in); act.Kind != AutoStarted {
				t.Fatalf("not started: %+v", act)
			}
			parkNoExit := func() {
				t.Helper()
				for i := 0; i < 3; i++ {
					d := a.next()
					if d.Kind != DecRun {
						t.Fatalf("try %d: not running: %+v", i, d)
					}
					a.x.Report(d, StepResult{Outcome: StepFailed, Why: why})
					a.c.add(samePathWindow + time.Second) // a distinct try each time
				}
				if d := a.next(); d.Kind != DecBlocked {
					t.Fatalf("not parked: %+v", d)
				}
				if run := a.x.runOf(t, sisters, andy); run.Code != code {
					t.Fatalf("park code %q, want %s", run.Code, code)
				}
			}
			fit := ResumeInput{Calm: true, LifePct: 100, Level: 20}
			parkNoExit()
			a.tickAuto(in) // the boss retry rule alone would wait for 2 more levels
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("lifted by the level rule at the same level: %+v", d)
			}
			a.x.ResumeTick(fit) // stamps the park time
			a.c.add(5 * time.Minute)
			if _, ok := a.x.ResumeTick(fit); ok {
				t.Fatal("lifted before the wait")
			}
			a.c.add(6 * time.Minute)
			if ref, ok := a.x.ResumeTick(fit); !ok || ref.Chunk != andy {
				t.Fatalf("not lifted after the wait: %v %v", ref, ok)
			}
			if d := a.next(); d.Kind != DecRun {
				t.Fatalf("does not run after the lift: %+v", d)
			}
			// it fails again, twice more, then only the player lifts it
			for n := 2; n <= 3; n++ {
				parkNoExit()
				a.c.add(12 * time.Minute)
				if _, ok := a.x.ResumeTick(fit); !ok {
					t.Fatalf("lift %d missing", n)
				}
				if d := a.next(); d.Kind != DecRun {
					t.Fatalf("lift %d: %+v", n, d)
				}
			}
			parkNoExit()
			a.c.add(24 * time.Hour)
			if _, ok := a.x.ResumeTick(fit); ok {
				t.Fatal("a fourth automatic lift: the cap is 3")
			}
		})
	}
}

// Card deathrules R5: a parked boss (two deaths) retries after ONE level gained, in two builds; the same state stays parked.
func TestReadyBossRetriesAfterOneLevel(t *testing.T) {
	for _, bd := range builds {
		t.Run(bd.class, func(t *testing.T) {
			a := newReadyRig(t, bd.class, 20)
			a.c.add(2 * time.Hour)
			if act := a.tickAuto(AutoInput{Calm: true, Level: 20, Torso: true}); act.Kind != AutoStarted {
				t.Fatalf("start: %+v", act)
			}
			d := a.next()
			a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
			a.x.Report(d, StepResult{Outcome: StepDied, Why: "died"})
			in := AutoInput{Calm: true, Level: 20, Torso: true}
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecBlocked {
				t.Fatalf("same state must stay parked: %+v", d)
			}
			in.Level = 21
			a.tickAuto(in)
			if d := a.next(); d.Kind != DecRun {
				t.Fatalf("one level gained must retry: %+v", d)
			}
		})
	}
}
