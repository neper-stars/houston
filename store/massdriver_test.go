package store_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/store"
)

func TestMassDriver(t *testing.T) {
	data, err := os.ReadFile("../testdata/scenario-packet-driver-destination/game.m1")
	require.NoError(t, err)
	gs := store.New()
	require.NoError(t, gs.AddFile("game.m1", data))
	var source *store.PlanetEntity
	for _, p := range gs.PlanetsByOwner(0) {
		if p.MassDriverDest > 0 {
			assert.GreaterOrEqual(t, p.MassDriverWarp, 4)
			source = p
		} else {
			assert.Zero(t, p.MassDriverWarp, p.PlanetNumber)
		}
	}
	require.NotNil(t, source)

	source.MassDriverDest, source.MassDriverWarp = 12, 11
	source.SetDirty()
	written, err := gs.RegenerateMFile(0)
	require.NoError(t, err)
	again := store.New()
	require.NoError(t, again.AddFile("game.m1", written))
	p, ok := again.Planet(source.PlanetNumber)
	require.True(t, ok)
	assert.Equal(t, 12, p.MassDriverDest)
	assert.Equal(t, 11, p.MassDriverWarp)
}
