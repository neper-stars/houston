package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

// The number of designs given by the player blocks accounts for every design.
func TestFindDesignOwners_AllSamples(t *testing.T) {
	files, err := filepath.Glob("../testdata/scenario-*/*.m[0-9]")
	require.NoError(t, err)
	designs := 0
	for _, name := range files {
		raw, err := os.ReadFile(name)
		require.NoError(t, err)
		src, err := ParseSource(name, raw)
		require.NoError(t, err, name)
		owners := FindDesignOwners(src.Blocks)
		for i, b := range src.Blocks {
			if _, ok := b.(blocks.DesignBlock); ok {
				designs++
				assert.Contains(t, owners, i, name)
			}
		}
	}
	assert.Greater(t, designs, 50)
}

// Player 5 knows all the parts of a design of player 1.
func TestMergeDesign_FullDesignOfOtherPlayer(t *testing.T) {
	name := "../testdata/scenario-battle-continuation/game.m6"
	raw, err := os.ReadFile(name)
	require.NoError(t, err)
	gs := New()
	require.NoError(t, gs.AddFile(name, raw))

	hulls := map[int]int{} // by owner, for the design in slot 1
	for owner := range 6 {
		for _, d := range gs.DesignsByOwner(owner) {
			if d.DesignNumber == 1 && !d.IsStarbase {
				hulls[owner] = d.HullId
			}
		}
	}
	assert.Equal(t, data.HullMiniColonyShip, hulls[1])
	assert.Equal(t, data.HullColonyShip, hulls[5])
	assert.Len(t, gs.DesignsByOwner(5), 7+5)
}
