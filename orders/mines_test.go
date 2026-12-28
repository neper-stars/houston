package orders_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

// TestEngine_LayMines starts from the usual test game some years later: fleet 6 is a scout with a
// Mine Dispenser 50, at the homeworld.
func TestEngine_LayMines(t *testing.T) {
	const minelayer = 6
	for name, tt := range map[string]struct {
		task orders.Task
		want []int64 // mines: each year the field loses 6%, at least 10, then gets 50
	}{
		"one year":  {orders.LayMines(1), []int64{50, 40, 30}},
		"two years": {orders.LayMines(2), []int64{50, 90, 80}},
		"forever":   {orders.LayMines(orders.Forever), []int64{50, 90, 130, 170, 210, 248}},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGame(t)
			for _, file := range []string{"game.hst", "game.xy", "game.m1", "game.m2"} {
				content, err := os.ReadFile(filepath.Join("../testdata/scenario-engine-minelayer", file))
				require.NoError(t, err)
				require.NoError(t, os.WriteFile(filepath.Join(g.dir, file), content, 0o600))
			}
			for year, want := range tt.want {
				gs := g.playTurn(t, func(f *orders.File) {
					if year == 0 {
						require.NoError(t, f.ChangeWaypoint(minelayer, 0, atHome, 0, tt.task))
					}
				})
				assert.Equal(t, want, mines(t, gs), "year %d", year+1)
			}
		})
	}
}

func mines(t *testing.T, gs *store.GameStore) (total int64) {
	t.Helper()
	for _, m := range gs.Minefields() {
		assert.Equal(t, []int{homeX, homeY}, []int{m.X, m.Y})
		total += m.MineCount
	}
	return total
}

// TestEngine_DetonateMinefield checks the decay: 25% more, and the same the next year without any
// other order.
func TestEngine_DetonateMinefield(t *testing.T) {
	const minelayer = 6
	g := newGame(t)
	for _, file := range []string{"game.hst", "game.xy", "game.m1", "game.m2"} {
		content, err := os.ReadFile(filepath.Join("../testdata/scenario-engine-minelayer", file))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(g.dir, file), content, 0o600))
	}
	g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.ChangeWaypoint(minelayer, 0, atHome, 0, orders.LayMines(3)))
	})
	detonate := func(number int, detonate bool) func(f *orders.File) {
		return func(f *orders.File) {
			require.ErrorIs(t, f.DetonateMinefield(number, detonate), orders.ErrInvalidOrder, "another race")
			f.AsRace(blocks.PRTSpaceDemolition)
			require.NoError(t, f.DetonateMinefield(number, detonate))
			require.ErrorIs(t, f.DetonateMinefield(number+1, detonate), orders.ErrInvalidOrder, "no such field")
		}
	}
	gs := g.playTurn(t, func(*orders.File) {})
	require.Len(t, gs.Minefields(), 1)
	field := gs.Minefields()[0]
	assert.Equal(t, int64(90), field.MineCount)
	assert.False(t, field.Detonating)

	// It loses 31% (4 for the planet, 2 and 25), but never less than 31 mines. The explosion destroys the fleet that lays
	// the mines.
	assert.True(t, hasFleet(gs, minelayer))
	gs = g.playTurn(t, detonate(field.Number, true))
	assert.False(t, hasFleet(gs, minelayer))
	assert.Equal(t, int64(90-31), mines(t, gs))
	assert.True(t, gs.Minefields()[0].Detonating)
	gs = g.playTurn(t, func(*orders.File) {})
	assert.Equal(t, int64(59-31), mines(t, gs))
	gs = g.playTurn(t, detonate(field.Number, false))
	assert.Equal(t, int64(28-10), mines(t, gs))
}

func hasFleet(gs *store.GameStore, number int) bool {
	_, ok := gs.Fleet(0, number)
	return ok
}

func TestLayMines_Invalid(t *testing.T) {
	m, err := os.ReadFile(filepath.Join(gameDir, "game.m1"))
	require.NoError(t, err)
	for _, years := range []int{-1, 0, orders.Forever + 1} {
		require.ErrorIs(t, newOrders(t, m).ChangeWaypoint(scout, 0, atHome, 0, orders.LayMines(years)), orders.ErrInvalidOrder)
	}
}
