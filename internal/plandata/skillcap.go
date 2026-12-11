package plandata

// SkillCapClvl is the lowest character level at which the nth point (n >= 1) of a skill with the given required
// level can be bought: game.exe refuses a point once clvl < reqlevel + points held (V: FUN_0054bd90,
// docs/research/decomp71-skill-cap-2026-12-10.md). The lint and the goal-file expansion share it.
func SkillCapClvl(reqLevel, n int) int {
	if n < 1 {
		n = 1
	}
	return reqLevel + n - 1
}
