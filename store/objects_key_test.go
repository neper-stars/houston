package store

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// This turn has a minefield 0 and a Mystery Trader 0, both with owner 0 in the file.
func TestObjectsOfDifferentKindsWithTheSameNumber(t *testing.T) {
	gs := New()
	require.NoError(t, gs.AddFileWithXY(filepath.Join("..", "testdata", "scenario-mysterytrader", "game.m1")))
	require.Len(t, gs.Minefields(), 2)
	require.Len(t, gs.AllObjects(), 3)

	trader, ok := gs.Object(ObjectTypeTrader, 0, 0)
	require.True(t, ok)
	require.True(t, trader.IsTrader())
	require.Equal(t, 1182, trader.X)

	minefield, ok := gs.Object(ObjectTypeMinefield, 0, 0)
	require.True(t, ok)
	require.True(t, minefield.IsMinefield())

	_, ok = gs.Object(ObjectTypeWormhole, 0, 0)
	require.False(t, ok)
}
