package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/store"
)

// Every design a player owns in the sample files was made with the design screen
// or by the game: the race must be able to use its hull and parts.
func TestDesigns_AvailableToTheirRace(t *testing.T) {
	files, err := filepath.Glob("../testdata/scenario-*/*.m[0-9]")
	require.NoError(t, err)
	checked := 0
	for _, name := range files {
		raw, err := os.ReadFile(name)
		require.NoError(t, err)
		src, err := store.ParseSource(name, raw)
		require.NoError(t, err, name)
		var race data.RaceTraits
		for _, b := range src.Blocks {
			if p, ok := b.(blocks.PlayerBlock); ok && p.PlayerNumber == src.PlayerIndex {
				race = data.RaceTraits{PRT: p.PRT, LRT: p.LRT, MTItems: p.MTItems}
			}
		}
		gs := store.New()
		require.NoError(t, gs.AddFile(name, raw), name)
		for _, d := range gs.DesignsByOwner(src.PlayerIndex) {
			block, ok := d.RawBlocks()[0].(blocks.DesignBlock)
			require.True(t, ok)
			if block.IsTransferred {
				continue // ships given by a player of another race
			}
			checked++
			assert.True(t, race.CanUseHull(d.HullId), "%s: hull of %s, %+v", name, d.Name, race)
			for _, part := range d.EquippedItems() {
				assert.True(t, race.CanUsePart(part.Category, part.ItemID), "%s: part %#x %d of %s, %+v", name, part.Category, part.ItemID, d.Name, race)
			}
		}
	}
	assert.Greater(t, checked, 50)
	t.Logf("%d designs checked", checked)
}
