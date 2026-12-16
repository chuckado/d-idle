package watch

import (
	"d2lod-bot/internal/d2"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"d2lod-bot/internal/points"
)

// state.planId and planName of GET /api/hero/build: a chosen plan names itself, the default plan and no plan stay empty,
// and the old state fields are unchanged.
func TestBuildStatePlanID(t *testing.T) {
	road := &points.Road{Plan: "Frozen Orb plan"}
	for _, c := range []struct {
		name   string
		v      points.BuildView
		wantID string
		want   string
	}{
		{"chosen", points.BuildView{State: points.BuildState{Build: "sor_a", Locked: true}, Road: road}, "sor_a", "Frozen Orb plan"},
		{"chosen without road", points.BuildView{State: points.BuildState{Build: "sor_a", Locked: true}}, "sor_a", ""},
		{"default", points.BuildView{State: points.BuildState{Build: "sor_a", Source: "default"}, Road: road}, "", ""},
		{"none", points.BuildView{}, "", ""},
	} {
		b, err := json.Marshal(withPlanID(c.v))
		if err != nil {
			t.Fatal(err)
		}
		var m struct {
			State map[string]any `json:"state"`
		}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		if m.State["planId"] != c.wantID || m.State["planName"] != c.want {
			t.Errorf("%s: planId %v planName %v", c.name, m.State["planId"], m.State["planName"])
		}
		for _, k := range []string{"locked", "respecs", "autoSpend", "rev"} {
			if _, ok := m.State[k]; !ok {
				t.Errorf("%s: state.%s lost", c.name, k)
			}
		}
	}
}

// The wire shape of GET /api/hero/build (state.planId, state.planName included) is pinned per class.
func TestContractShapesHeroBuild(t *testing.T) {
	for _, c := range []struct {
		class d2.Class
		name  string
		build string
	}{{d2.Sorceress, "sorceress", "sor_a"}, {d2.Paladin, "paladin", "pal_a"}} {
		r := newPointsRig(t, c.class)
		api := NewPointsAPI()
		api.Bind(r.desk)
		var bodies [][]byte
		for _, lock := range []bool{false, true} {
			if lock {
				if rep := r.desk.SetBuild(c.build, false); !rep.OK {
					t.Fatalf("%s lock: %+v", c.name, rep)
				}
			}
			w := httptest.NewRecorder()
			api.Handler().ServeHTTP(w, httptest.NewRequest("GET", BuildRoute, nil))
			if w.Code != 200 {
				t.Fatalf("%s: %d %s", c.name, w.Code, w.Body)
			}
			bodies = append(bodies, w.Body.Bytes())
		}
		checkShapeUnion(t, "app-hero-build-"+c.name, bodies...)
	}
}
