package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

// Coordinates in the test game.
const (
	homeX, homeY   = 1157, 1107
	crazyX, crazyY = 1141, 1141
)

var (
	atHome  = orders.AtPlanet(homeworld, homeX, homeY)
	atCrazy = orders.AtPlanet(crazyHorse, crazyX, crazyY)
)

type cargoOrders = [blocks.TransportCargoTypeCount]blocks.TransportOrder

func findFleet(gs *store.GameStore, number int) *store.FleetEntity {
	for _, f := range gs.FleetsByOwner(me) {
		if f.FleetNumber == number {
			return f
		}
	}
	return nil
}

func getFleet(t *testing.T, gs *store.GameStore, number int) *store.FleetEntity {
	t.Helper()
	f := findFleet(gs, number)
	require.NotNil(t, f, "fleet %d should exist", number)
	return f
}

func TestEngine_AddWaypoint(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.AddWaypoint(scout, 1, atCrazy, 7, orders.NoTask))
		require.NoError(t, f.AddWaypoint(destroyer, 1, orders.AtPoint(homeX+100, homeY), 6, orders.NoTask))
		require.NoError(t, f.AddWaypoint(armedProbe, 1, orders.AtFleet(me, destroyer, homeX, homeY), 6, orders.NoTask))
	})
	f := getFleet(t, gs, scout)
	assert.Equal(t, []int{crazyX, crazyY}, []int{f.X, f.Y}, "planet reached")
	f = getFleet(t, gs, destroyer)
	assert.Equal(t, []int{homeX + 36, homeY}, []int{f.X, f.Y}, "one year at warp 6 is 36 light years")
	f = getFleet(t, gs, armedProbe)
	assert.Equal(t, []int{homeX + 36, homeY}, []int{f.X, f.Y}, "the other fleet is followed")
}

func TestEngine_ChangeAndDeleteWaypoint(t *testing.T) {
	g := newGame(t)
	east, west := orders.AtPoint(homeX+100, homeY), orders.AtPoint(homeX-100, homeY)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.AddWaypoint(scout, 1, east, 6, orders.NoTask))
		require.NoError(t, f.ChangeWaypoint(scout, 1, west, 5, orders.NoTask))
		require.NoError(t, f.AddWaypoint(destroyer, 1, east, 6, orders.NoTask))
		require.NoError(t, f.AddWaypoint(destroyer, 2, west, 5, orders.NoTask))
		require.NoError(t, f.DeleteWaypoint(destroyer, 1))
	})
	for _, number := range []int{scout, destroyer} {
		f := getFleet(t, gs, number)
		assert.Equal(t, []int{homeX - 25, homeY}, []int{f.X, f.Y})
	}
}

func TestEngine_TransportAndColonize(t *testing.T) {
	g := newGame(t)
	load := cargoOrders{}
	load[blocks.CargoColonists] = blocks.TransportOrder{Action: blocks.TransportTaskLoadExactly, Value: 20}
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.ChangeWaypoint(freighter, 0, atHome, 0, orders.Transport(load)))
		require.NoError(t, f.ChangeWaypoint(colonyShip, 0, atHome, 0, orders.Transport(load)))
		require.NoError(t, f.AddWaypoint(colonyShip, 1, atCrazy, 7, orders.Colonize))
	})
	assert.Equal(t, int64(2000), getFleet(t, gs, freighter).GetCargo().Population, "20 kT of colonists")
	assert.Nil(t, findFleet(gs, colonyShip), "the colony ship is used up")
	planet, ok := gs.Planet(crazyHorse)
	require.True(t, ok)
	assert.Equal(t, me, planet.Owner)
}

func TestEngine_TransportAbove255(t *testing.T) {
	g := newGame(t)
	load := cargoOrders{}
	load[blocks.CargoColonists] = blocks.TransportOrder{Action: blocks.TransportTaskLoadExactly, Value: 256 + 5}
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.ChangeWaypoint(freighter, 0, atHome, 0, orders.Transport(load)))
	})
	assert.Equal(t, int64(21000), getFleet(t, gs, freighter).GetCargo().Population, "the 210 kT hold is full")
}

func TestEngine_MergeAndScrapTasks(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.ChangeWaypoint(destroyer, 0, orders.AtFleet(me, armedProbe, homeX, homeY), 0, orders.MergeFleet))
		require.NoError(t, f.ChangeWaypoint(miner, 0, atHome, 0, orders.ScrapFleet))
	})
	assert.Nil(t, findFleet(gs, destroyer))
	assert.Nil(t, findFleet(gs, miner))
	assert.Equal(t, 2, getFleet(t, gs, armedProbe).TotalShips())
}

func TestEngine_RepeatAndPatrol(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.AddWaypoint(scout, 1, atCrazy, 7, orders.NoTask))
		require.NoError(t, f.AddWaypoint(scout, 2, atHome, 7, orders.NoTask))
		require.NoError(t, f.RepeatOrders(scout, true))
		require.NoError(t, f.ChangeWaypoint(destroyer, 0, atHome, 0, orders.Patrol(3)))
	})
	assert.True(t, getFleet(t, gs, scout).RepeatOrders)
	patrol := getFleet(t, gs, destroyer).Waypoints[0]
	assert.Equal(t, blocks.WaypointTaskPatrol, patrol.Task)

	g.playTurn(t, func(*orders.File) {})
	gs = g.playTurn(t, func(f *orders.File) { require.NoError(t, f.RepeatOrders(scout, false)) })
	f := getFleet(t, gs, scout)
	assert.Equal(t, []int{crazyX, crazyY}, []int{f.X, f.Y}, "third trip: at Crazy Horse again")
	assert.False(t, f.RepeatOrders)
}

func TestEngine_RemoteMining(t *testing.T) {
	g := newGame(t)
	surface := func(gs *store.GameStore) int64 {
		p, ok := gs.Planet(crazyHorse)
		require.True(t, ok)
		return p.Ironium + p.Boranium + p.Germanium
	}
	before := surface(g.playTurn(t, func(f *orders.File) {
		// This ship runs out of fuel at warp 7. It needs two years at warp 5.
		require.NoError(t, f.AddWaypoint(miner, 1, atCrazy, 5, orders.RemoteMine))
		// Only a scanner shows the minerals on the planet
		require.NoError(t, f.AddWaypoint(scout, 1, atCrazy, 7, orders.NoTask))
	}))
	g.playTurn(t, func(*orders.File) {})
	after := surface(g.playTurn(t, func(*orders.File) {}))
	assert.Greater(t, after, before)
}
