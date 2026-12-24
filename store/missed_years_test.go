package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
	"github.com/neper-stars/houston/store"
)

// The game adds each new year at the end of the .m file of a player who does not play. The other
// player of this game missed all of them.
func TestAddFile_MissedYears(t *testing.T) {
	content, err := os.ReadFile("../testdata/scenario-engine-minelayer/game.m2")
	require.NoError(t, err)
	list, err := parser.FileData(content).BlockList()
	require.NoError(t, err)
	years, last, population := 0, uint16(0), int64(0)
	for _, block := range list {
		switch b := block.(type) {
		case blocks.FileHeader:
			years++
			last = b.Turn
		case blocks.PlanetBlock:
			if b.Owner == 1 {
				population = b.Population
			}
		}
	}
	require.Greater(t, years, 5)

	gs := store.New()
	require.NoError(t, gs.AddFile("game.m2", content))
	assert.Equal(t, last, gs.Turn)
	source, ok := gs.Source("game.m2")
	require.True(t, ok)
	assert.Equal(t, last, source.Turn)
	require.Len(t, source.Earlier, years-1)
	assert.Less(t, source.Earlier[0].Turn, last)

	planets := gs.PlanetsByOwner(1)
	require.Len(t, planets, 1)
	assert.Equal(t, population*100, planets[0].Population, "the population of the last year")
	assert.Equal(t, last, planets[0].Meta().Turn)
}

// Fleets and own planets of an earlier year are not those of today, but what was seen of other
// planets stays known.
func TestAddFile_MissedYearsAreOld(t *testing.T) {
	dir := "../testdata/scenario-engine-minelayer"
	first, err := os.ReadFile(filepath.Join("../testdata/scenario-engine", "game.m1"))
	require.NoError(t, err)
	second, err := os.ReadFile(filepath.Join(dir, "game.m1"))
	require.NoError(t, err)

	alone, both := store.New(), store.New()
	require.NoError(t, alone.AddFile("game.m1", second))
	require.NoError(t, both.AddFile("game.m1", append(first, second...)))
	assert.Equal(t, alone.Turn, both.Turn)
	assert.Len(t, both.FleetsByOwner(0), len(alone.FleetsByOwner(0)))
	assert.Len(t, both.PlanetsByOwner(0), len(alone.PlanetsByOwner(0)))
	assert.GreaterOrEqual(t, len(both.Events), len(alone.Events))
}
