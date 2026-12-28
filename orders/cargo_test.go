package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/parser"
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
	assert.ErrorIs(t, f.TransferCargo(freighter, atHome, orders.Cargo{Ironium: 1 << 31}), orders.ErrInvalidOrder)
	object := orders.AtObject(1, homeX, homeY)
	assert.ErrorIs(t, f.TransferCargo(freighter, object, orders.Cargo{Colonists: 1}), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.TransferCargo(freighter, object, orders.Cargo{Fuel: 1}), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.Jettison(freighter, orders.Cargo{}), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.Jettison(freighter, orders.Cargo{Ironium: 1 << 31}), orders.ErrInvalidOrder)
	assert.Zero(t, f.Len())
}

func TestGiveMinerals(t *testing.T) {
	f := startOrders(t)
	const them = me + 1
	theirs := orders.AtFleet(them, 3, homeX, homeY)
	require.NoError(t, f.GiveMinerals(homeworld, theirs, 5, 0, 300))
	x, err := f.Bytes()
	require.NoError(t, err)
	list, err := parser.FileData(x).BlockList()
	require.NoError(t, err)
	found := 0
	for _, b := range list {
		if b, ok := b.(blocks.ManualMediumLoadUnloadTaskBlock); ok {
			found++
			assert.Equal(t, homeworld, b.FleetNumber)
			assert.Equal(t, blocks.WaypointTargetPlanet, b.SourceType())
			assert.Equal(t, them<<9|3, b.TargetNumber)
			assert.Equal(t, blocks.WaypointTargetFleet, b.TargetType())
			assert.Equal(t, []int{-5, 0, -300, 0, 0}, []int{b.Ironium, b.Boranium, b.Germanium, b.Colonists, b.Fuel})
		}
	}
	assert.Equal(t, 1, found)

	assert.ErrorIs(t, f.GiveMinerals(homeworld, theirs, 0, 0, 0), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.GiveMinerals(homeworld, theirs, -1, 0, 0), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.GiveMinerals(homeworld, atHome, 1, 0, 0), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.GiveMinerals(homeworld, orders.AtFleet(me, freighter, homeX, homeY), 1, 0, 0), orders.ErrInvalidOrder)
	assert.Equal(t, 1, f.Len())
}

func TestTransferCargo_LargeAmounts(t *testing.T) {
	f := startOrders(t)
	require.NoError(t, f.TransferCargo(freighter, atHome, orders.Cargo{Ironium: 40000, Colonists: -3}))
	x, err := f.Bytes()
	require.NoError(t, err)
	list, err := parser.FileData(x).BlockList()
	require.NoError(t, err)
	found := 0
	for _, b := range list {
		if b, ok := b.(blocks.ManualLargeLoadUnloadTaskBlock); ok {
			found++
			assert.Equal(t, []int{40000, 0, 0, -3, 0}, []int{b.Ironium, b.Boranium, b.Germanium, b.Colonists, b.Fuel})
		}
	}
	assert.Equal(t, 1, found)
}

func TestEngine_Jettison(t *testing.T) {
	g := newGame(t)
	x := homeX + 60
	g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.TransferCargo(freighter, atHome, orders.Cargo{Colonists: 50, Ironium: 20}))
		require.NoError(t, f.AddWaypoint(freighter, 1, orders.AtPoint(x, homeY), 8, orders.NoTask))
	})
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.Jettison(freighter, orders.Cargo{Ironium: 17}))
		require.NoError(t, f.Jettison(freighter, orders.Cargo{Ironium: -2}))
	})
	after := getFleet(t, gs, freighter)
	require.Equal(t, []int{x, homeY}, []int{after.X, after.Y})
	assert.Equal(t, int64(5), after.GetCargo().Ironium)
	assert.Equal(t, int64(5000), after.GetCargo().Population)
}

func TestEngine_TransferWithSalvage(t *testing.T) {
	g := newGame(t)
	x := homeX + 60
	there := orders.AtPoint(x, homeY)
	g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.AddWaypoint(freighter, 1, there, 8, orders.NoTask))
		require.NoError(t, f.AddWaypoint(destroyer, 1, there, 8, orders.NoTask))
	})
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.ChangeWaypoint(destroyer, 0, there, 0, orders.ScrapFleet))
	})
	require.Len(t, gs.Salvage(), 1, "the scrapped fleet leaves a salvage")
	s := gs.Salvage()[0]
	require.Equal(t, []int{x, homeY}, []int{s.X, s.Y})
	require.Greater(t, s.Ironium, 5)
	id := blocks.ObjectTypePacketSalvage<<13 | s.Owner<<9 | s.Number
	after := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.TransferCargo(freighter, orders.AtObject(id, x, homeY), orders.Cargo{Ironium: 5}))
	})
	assert.Equal(t, int64(5), getFleet(t, after, freighter).GetCargo().Ironium)
}
