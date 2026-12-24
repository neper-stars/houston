package orders_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestLayMines_Invalid(t *testing.T) {
	m, err := os.ReadFile(filepath.Join(gameDir, "game.m1"))
	require.NoError(t, err)
	for _, years := range []int{-1, 0, orders.Forever + 1} {
		require.ErrorIs(t, newOrders(t, m).ChangeWaypoint(scout, 0, atHome, 0, orders.LayMines(years)), orders.ErrInvalidOrder)
	}
}
