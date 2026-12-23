package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/orders"
)

// In the test game each fleet has one ship, and the design slot of this ship
// is the number of the fleet.

func TestEngine_FleetComposition(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.MergeFleets(armedProbe, scout, colonyShip, destroyer))
		// Fleets 1, 2 and 4 are gone: the new one is number 1
		require.NoError(t, f.SplitFleet(armedProbe, 1, map[int]int{scout: 1, destroyer: 1}))
		require.NoError(t, f.MoveShips(1, freighter, map[int]int{destroyer: -1, freighter: 1}))
		require.NoError(t, f.RenameFleet(1, "Explorers"))
	})
	ships := map[int][]int{}
	for _, f := range gs.FleetsByOwner(me) {
		for slot, count := range f.ShipCounts {
			for ; count > 0; count-- {
				ships[f.FleetNumber] = append(ships[f.FleetNumber], slot)
			}
		}
	}
	assert.Equal(t, map[int][]int{
		armedProbe: {armedProbe, colonyShip},
		1:          {scout, freighter},
		freighter:  {destroyer},
		miner:      {miner},
	}, ships)
	assert.Equal(t, "Explorers", getFleet(t, gs, 1).Name())
}

func TestFleetOrders_Invalid(t *testing.T) {
	f := startOrders(t)
	for name, err := range map[string]error{
		"merge nothing":     f.MergeFleets(scout),
		"merge into itself": f.MergeFleets(scout, scout),
		"split nothing":     f.SplitFleet(scout, 6, nil),
		"unknown slot":      f.MoveShips(scout, destroyer, map[int]int{16: 1}),
		"same fleet":        f.MoveShips(scout, scout, map[int]int{1: 1}),
		"no name":           f.RenameFleet(scout, ""),
	} {
		assert.ErrorIs(t, err, orders.ErrInvalidOrder, name)
	}
	assert.Zero(t, f.Len())
}
