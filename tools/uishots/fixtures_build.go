package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"

	"d2lod-bot/internal/d2"
	"d2lod-bot/internal/data"
	"d2lod-bot/internal/points"
	"d2lod-bot/internal/watch"
)

// newFxBuildAPI is the stateful desk behind GET /api/hero/build and POST /api/hero/build and /api/respec (-scenario ok / refuse; card
// uishotsbuild). It is the real points desk (the same one mountBuilds uses for the frozen pages) over a fixture hero of the served
// class, standing in town with the free respec open and the plan switch on. ok: the hero has no build yet, so a choose locks it and
// the next GET shows it, then a respec order is stored and the next GET shows the running respec. refuse: the hero follows a locked
// plan with the free respec used and no paid one, so every POST answers the bot's own 409 words ("locked", "not_now"). No engine
// runs behind it: the respec only records the order (V: internal/points/switch.go), the plan table does not change in the fixture.
func newFxBuildAPI(dir string) (*watch.PointsAPI, error) {
	kind := builtClasses[fxClass]
	if kind.name == "" {
		kind = builtClasses["paladin"]
	}
	dir, err := os.MkdirTemp(dir, "build-")
	if err != nil {
		return nil, err
	}
	token := d2.TokenOpen
	if fxRefusing() {
		token = d2.TokenUsed
		if err := os.WriteFile(filepath.Join(dir, "Fixture.points.json"), []byte(kind.locked), 0o600); err != nil {
			return nil, err
		}
	}
	p := d2.Player{Class: kind.class, Level: 14, Strength: 30, Vitality: 40, StatPoints: 3, SkillPoints: 1, Gold: 1240, StashGold: 20000, Area: 1}
	tb := points.Tables{
		Classes: []*data.CharClass{{Name: kind.name, Code: kind.code, Str: 25, LifePerVit: 12, ManaPerEnergy: 6}},
		Skills:  []*data.Skill{{ID: 96, Key: kind.skills[0], Name: kind.skills[0], Class: kind.code, Page: 1, ReqLevel: 1, MaxLevel: 20, Aura: true}},
	}
	row := func(n int, s string, pts int) points.PreviewRow {
		return points.PreviewRow{Clvl: n, Skills: []points.PreviewSkill{{Skill: s, Points: pts}}, Stats: map[string]int{"vit": 5}}
	}
	d := points.NewDesk(points.Config{
		Hero: "Fixture", T: tb, Dir: dir,
		Builds: func() []points.BuildInfo {
			k := kind.skills
			pre := []points.PreviewRow{row(2, k[0], 1), row(6, k[2], 2), row(14, k[1], 1), row(30, k[0], 2)}
			var out []points.BuildInfo
			for _, t := range kind.tables {
				out = append(out, points.BuildInfo{Name: t, Label: t, Class: kind.name, Tier: points.BuildSupported, Preview: pre})
			}
			return out
		},
		Respec: func() points.RespecParams { return points.RespecParams{BaseGold: 1000, PerLevel: 100} },
		Player: func() *d2.Player { q := p; return &q },
		Fresh:  func(context.Context) (*d2.Player, error) { q := p; return &q, nil },
	})
	d.SetSwitch(&points.SwitchHooks{Token: func(int) d2.RespecToken { return token }})
	api := watch.NewPointsAPI()
	api.Bind(d)
	return api, nil
}

// mountFxBuild routes the three verbs and the GET: a GET with a Referer (a page variant) keeps the frozen picture.
func mountFxBuild(fx *actionFx, dir string) error {
	api, err := newFxBuildAPI(dir)
	if err != nil {
		return err
	}
	fx.mux.HandleFunc(watch.BuildRoute, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost:
			api.BuildPostHandler(ao(r)).ServeHTTP(w, r)
		case r.Referer() != "":
			fx.next.ServeHTTP(w, r)
		default:
			api.Handler().ServeHTTP(w, r)
		}
	})
	fx.mux.HandleFunc(watch.RespecRoute, func(w http.ResponseWriter, r *http.Request) { api.RespecPostHandler(ao(r)).ServeHTTP(w, r) })
	return nil
}
