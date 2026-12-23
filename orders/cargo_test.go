package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

func TestEngine_TransferCargo(t *testing.T) {
	g := newGame(t)
	before := g.state(t)
	planet, ok := before.Planet(homeworld)
	require.True(t, ok)
	require.Greater(t, planet.Ironium, int64(20))

	gs := g.playTurn(t, func(f *orders.File) {
		// Medium size, then small sizes in both directions
		require.NoError(t, f.TransferCargo(freighter, atHome, orders.Cargo{Colonists: 150, Ironium: 20}))
		require.NoError(t, f.TransferCargo(freighter, atHome, orders.Cargo{Colonists: -30}))
		require.NoError(t, f.TransferCargo(colonyShip, orders.AtFleet(me, freighter, homeX, homeY), orders.Cargo{Colonists: 10, Ironium: 5}))
	})
	c := getFleet(t, gs, freighter).GetCargo()
	assert.Equal(t, int64(11000), c.Population)
	assert.Equal(t, int64(15), c.Ironium)
	assert.Zero(t, c.Boranium)
	c = getFleet(t, gs, colonyShip).GetCargo()
	assert.Equal(t, int64(1000), c.Population)
	assert.Equal(t, int64(5), c.Ironium)
}

func TestEngine_TransferFuel(t *testing.T) {
	g := newGame(t)
	fuel := func(gs *store.GameStore, number int) int64 { return getFleet(t, gs, number).GetCargo().Fuel }
	// Burn some fuel, away from the starbase that would refill the tanks
	x := homeX + 60
	before := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.AddWaypoint(destroyer, 1, orders.AtPoint(x, homeY), 8, orders.NoTask))
		require.NoError(t, f.AddWaypoint(scout, 1, orders.AtPoint(x, homeY), 8, orders.NoTask))
	})
	after := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.TransferCargo(destroyer, orders.AtFleet(me, scout, x, homeY), orders.Cargo{Fuel: 7}))
	})
	assert.Equal(t, fuel(before, destroyer)+7, fuel(after, destroyer))
	assert.Equal(t, fuel(before, scout)-7, fuel(after, scout))
}

func TestTransferCargo_Invalid(t *testing.T) {
	f := startOrders(t)
	assert.ErrorIs(t, f.TransferCargo(freighter, atHome, orders.Cargo{}), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.TransferCargo(freighter, orders.AtPoint(1, 1), orders.Cargo{Ironium: 1}), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.TransferCargo(freighter, atHome, orders.Cargo{Ironium: 40000}), orders.ErrInvalidOrder)
	assert.Zero(t, f.Len())
}
