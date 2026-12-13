package game

// AutoFinish exposes the timer callback to external tests.
func (g *Game) AutoFinish(id int64) { g.autoFinish(id) }
