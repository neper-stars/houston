package orders_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

// The tests in this package that call playTurn give orders to the real game and
// look at the turn it generates. They are skipped unless HOUSTON_ENGINE_DIR is
// set. See tools/engine/README.md.

const (
	gameDir    = "../testdata/scenario-engine"
	engineTag  = "houston-engine"
	me         = 0
	homeworld  = 14
	crazyHorse = 11 // planet 38 light years from the homeworld
)

// Fleets owned by player 0 at the start of the test game, all at the homeworld.
const (
	armedProbe = iota
	scout
	colonyShip
	freighter
	destroyer
	miner
)

// engineSlots limits the number of games running at the same time.
var engineSlots = make(chan struct{}, 8)

// newOrders starts an order file for a .m file with the registration found in
// one of the sample files.
func newOrders(t *testing.T, mFile []byte) *orders.File {
	t.Helper()
	x, err := os.ReadFile("../testdata/scenario-research-next-change/game.x1")
	require.NoError(t, err)
	reg, err := orders.RegistrationFromOrderFile(x)
	require.NoError(t, err)
	f, err := orders.New(mFile, reg)
	require.NoError(t, err)
	return f
}

// game is a directory with the files of a game in progress.
type game struct {
	dir string
}

func newGame(t *testing.T) *game {
	t.Helper()
	if os.Getenv("HOUSTON_ENGINE_DIR") == "" {
		t.Skip("HOUSTON_ENGINE_DIR is not set")
	}
	t.Parallel()
	g := &game{dir: t.TempDir()}
	for _, name := range []string{"game.hst", "game.xy", "game.m1", "game.m2"} {
		data, err := os.ReadFile(filepath.Join(gameDir, name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(g.dir, name), data, 0o600))
	}
	return g
}

// state reads the game as player 0 sees it.
func (g *game) state(t *testing.T) *store.GameStore {
	t.Helper()
	gs := store.New()
	for _, name := range []string{"game.xy", "game.m1"} {
		data, err := os.ReadFile(filepath.Join(g.dir, name))
		require.NoError(t, err)
		require.NoError(t, gs.AddFile(name, data))
	}
	return gs
}

// playTurn submits the orders added by give, generates one turn with the real
// game and returns what player 0 sees afterwards.
func (g *game) playTurn(t *testing.T, give func(f *orders.File)) *store.GameStore {
	t.Helper()
	m, err := os.ReadFile(filepath.Join(g.dir, "game.m1"))
	require.NoError(t, err)
	f := newOrders(t, m)
	give(f)
	x, err := f.Bytes()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(g.dir, "game.x1"), x, 0o600))

	engineSlots <- struct{}{}
	defer func() { <-engineSlots }()
	engineDir, err := filepath.Abs(os.Getenv("HOUSTON_ENGINE_DIR"))
	require.NoError(t, err)
	cmd := exec.Command("docker", "run", "--rm", "--network", "none", "--memory", "700m", //nolint:gosec // test helper
		"-v", engineDir+":/engine:ro", "-v", g.dir+":/game",
		engineTag, fmt.Sprint(os.Getuid()), fmt.Sprint(os.Getgid()))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	gs := g.state(t)
	require.Equal(t, uint16(f.Turn()+1), gs.Turn, "the host should have generated one turn")
	return gs
}
