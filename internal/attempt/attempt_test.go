package attempt

import (
	"errors"
	"fmt"
	"testing"

	"d2lod-bot/internal/boss"
)

func TestClassify(t *testing.T) {
	full := []string{"stage", "approach", "attack", "stage-retreat", "attack"}
	cases := []struct {
		name         string
		in           Input
		class, cause string
		detail       string
	}{
		{"kill", Input{Killed: true}, Kill, "", ""},
		{"cancelled", Input{Cancelled: true, Err: "context canceled"}, Void, Harness, ""},
		{"nav", Input{Err: "nav: no path to the arena"}, Behaviour, Nav, ""},
		{"too weak", Input{Err: boss.ErrTooWeak.Error()}, Behaviour, NeverStarted, "gate"},
		{"left arena", Input{Err: boss.ErrLeftArena.Error()}, Behaviour, LeftRoute, ""},
		{"timeout", Input{Err: boss.ErrTimeout.Error()}, Behaviour, Stall, ""},
		{"escaped", Input{Err: boss.ErrEscaped.Error()}, Behaviour, Misfire, "retreat"},
		{"unknown error", Input{Err: "weird"}, Void, Harness, ""},
		{"died, all checks held: power", Input{Err: boss.ErrDead.Error(), Phases: full}, Power, DiedCorrect, ""},
		{"died, retreat off: behaviour", Input{Err: boss.ErrDead.Error(), Phases: []string{"attack"}}, Behaviour, Misfire, "retreat"},
		{"died, retreat never fired", Input{Err: boss.ErrDead.Error(), Phases: []string{"stage", "attack"}}, Behaviour, Misfire, "retreat"},
		{"died, trip never came back", Input{Err: boss.ErrDead.Error(), Phases: []string{"stage", "attack", "retreat"}}, Behaviour, Misfire, "heal"},
		{"died, idle before retreat", Input{Err: boss.ErrDead.Error(), Phases: []string{"stage", "retreat", "attack"}}, Behaviour, Stall, ""},
		{"died, no phases is void", Input{Err: boss.ErrDead.Error()}, Void, Harness, ""},
		{"left game, trips left", Input{Err: boss.ErrChicken.Error(), Phases: full}, Behaviour, Misfire, "retreat"},
		{"left game, trips used", Input{Err: boss.ErrChicken.Error(), Phases: append(append([]string{}, full...), "retreat-limit", "chicken")}, Power, DiedCorrect, ""},
	}
	for _, c := range cases {
		got := Classify(c.in)
		if got.Class != c.class || got.Cause != c.cause || got.Detail != c.detail {
			t.Errorf("%s: %+v, want %s/%s/%s", c.name, got, c.class, c.cause, c.detail)
		}
		if !Valid(got.Class, got.Cause, got.Detail) {
			t.Errorf("%s: %+v is outside the closed set", c.name, got)
		}
	}
}

// Every sentinel error of the boss package classifies, and a wrapped one still does (the text is what the log keeps).
func TestSentinelsClassify(t *testing.T) {
	for _, e := range []error{boss.ErrBossNotFound, boss.ErrTimeout, boss.ErrEscaped, boss.ErrChicken, boss.ErrDead, boss.ErrLeftArena, boss.ErrTooWeak, boss.ErrAborted, boss.ErrBossLost} {
		r := Classify(Input{Err: fmt.Errorf("wrap: %w", e).Error(), Phases: []string{"attack"}})
		if r.Cause == Harness && r.Class == Void {
			t.Errorf("%v is unclassified: %+v", errors.Unwrap(fmt.Errorf("%w", e)), r)
		}
	}
}

func TestNeverPowerWithoutProof(t *testing.T) {
	for _, in := range []Input{{Err: "x"}, {Err: boss.ErrTimeout.Error(), Phases: []string{"stage", "attack", "retreat", "attack"}}, {}} {
		if Classify(in).Class == Power {
			t.Errorf("%+v is power without a death", in)
		}
	}
}

func TestOwnExitIsBehaviourNotVoid(t *testing.T) {
	r := Classify(Input{Err: "context canceled", OwnExit: true, Cancelled: true})
	if r.Class != Behaviour || r.Cause != Misfire || r.Detail != "retreat" || !Valid(r.Class, r.Cause, r.Detail) {
		t.Fatalf("own exit: %+v", r)
	}
	if r := Classify(Input{Err: "context canceled", Cancelled: true}); r.Class != Void {
		t.Fatalf("outside cancel: %+v", r)
	}
}
