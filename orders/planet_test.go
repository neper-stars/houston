package orders_test

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/parser"
	"github.com/neper-stars/houston/store"
)

func playerBlock(t *testing.T, gs *store.GameStore) blocks.PlayerBlock {
	t.Helper()
	entity, ok := gs.Player(me)
	require.True(t, ok)
	p, ok := entity.RawBlocks()[0].(blocks.PlayerBlock)
	require.True(t, ok)
	return p
}

func TestEngine_Research(t *testing.T) {
	g := newGame(t)
	before := playerBlock(t, g.state(t))
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.Research(77, orders.Weapons, orders.Propulsion))
	})
	after := playerBlock(t, gs)
	assert.Equal(t, 77, after.ResearchPercentage)
	assert.Equal(t, orders.Weapons, after.CurrentResearchField)
	assert.Equal(t, orders.Propulsion, after.NextResearchField)

	// The points spent tell which field is really researched.
	assert.Equal(t, before.Tech, after.Tech)
	assert.Greater(t, after.TechProgress.Weapons, before.TechProgress.Weapons)
	assert.Equal(t, before.TechProgress.Propulsion, after.TechProgress.Propulsion)
}

func TestSettings_Invalid(t *testing.T) {
	const none = orders.NoPlanet
	f := startOrders(t)
	for name, err := range map[string]error{
		"packet speed": f.Settings(homeworld, orders.PlanetSettings{RouteTo: none, PacketTo: crazyHorse}),
		"route":        f.Settings(homeworld, orders.PlanetSettings{RouteTo: 1023, PacketTo: none}),
		"planet":       f.Settings(-1, orders.PlanetSettings{RouteTo: none, PacketTo: none}),
	} {
		assert.ErrorIs(t, err, orders.ErrInvalidOrder, name)
	}
	assert.Zero(t, f.Len(), "refused orders must not be written")
}

func TestEngine_PlanetSettings(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.Settings(homeworld, orders.PlanetSettings{
			LeftoverToResearch: true, RouteTo: crazyHorse, PacketTo: orders.NoPlanet,
		}))
		require.NoError(t, f.Production(homeworld, []blocks.QueueItem{
			{ItemId: scout, Count: 1, ItemType: blocks.ProductionItemTypeCustom},
		}))
	})
	planet, ok := gs.Planet(homeworld)
	require.True(t, ok)
	assert.True(t, planet.NoResearch)
	assert.Equal(t, crazyHorse+1, planet.RouteTarget)
	built, ok := gs.Fleet(me, 6)
	require.True(t, ok)
	require.Len(t, built.Waypoints, 2, "the new fleet follows the route")
	assert.Equal(t, crazyHorse, built.Waypoints[1].PositionObject)
}

func TestEngine_Production(t *testing.T) {
	g := newGame(t)
	before, ok := g.state(t).Planet(homeworld)
	require.True(t, ok)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.Production(homeworld, []blocks.QueueItem{
			{ItemId: blocks.ProductionItemMine, Count: 3, ItemType: blocks.ProductionItemTypeStandard},
			{ItemId: blocks.ProductionItemFactory, Count: 200, ItemType: blocks.ProductionItemTypeStandard},
		}))
	})
	after, ok := gs.Planet(homeworld)
	require.True(t, ok)
	assert.Equal(t, before.Mines+3, after.Mines)
	assert.Greater(t, after.Factories, before.Factories)
	queue, ok := gs.ProductionQueue(homeworld)
	require.True(t, ok)
	require.Len(t, queue.Items, 1, "the mines are finished, factories remain")
	assert.Equal(t, blocks.ProductionItemFactory, queue.Items[0].ItemId)
}

func TestEngine_NewColonies(t *testing.T) {
	g := newGame(t)
	items := []blocks.ZipProdQueueItem{
		{ItemType: uint16(blocks.ProductionItemAutoFactories), Quantity: 10},
		{ItemType: uint16(blocks.ProductionItemAutoMines), Quantity: 1020},
	}
	gs := g.playTurn(t, func(f *orders.File) { require.NoError(t, f.NewColonies(true, items)) })
	assert.Equal(t, items, playerBlock(t, gs).ZipProdDefault.Items)
	assert.True(t, playerBlock(t, gs).ZipProdDefault.NoResearch)

	gs = g.playTurn(t, func(f *orders.File) { require.NoError(t, f.NewColonies(false, nil)) })
	assert.Empty(t, playerBlock(t, gs).ZipProdDefault.Items, "an empty template replaces the other one")
	assert.False(t, playerBlock(t, gs).ZipProdDefault.NoResearch)
}

func TestNewColonies(t *testing.T) {
	m, err := os.ReadFile("../testdata/scenario-engine/game.m1")
	require.NoError(t, err)
	mine := blocks.ZipProdQueueItem{Quantity: 1}
	for name, items := range map[string][]blocks.ZipProdQueueItem{
		"13 lines":      slices.Repeat([]blocks.ZipProdQueueItem{mine}, 13),
		"not automatic": {{ItemType: uint16(blocks.ProductionItemFactory), Quantity: 1}},
		"none":          {{}},
		"too many":      {{Quantity: 1021}},
	} {
		assert.Error(t, newOrders(t, m).NewColonies(false, items), name)
	}

	for name, items := range map[string][]blocks.ZipProdQueueItem{"empty": {}, "12 lines": slices.Repeat([]blocks.ZipProdQueueItem{mine}, 12)} {
		f := newOrders(t, m)
		require.NoError(t, f.NewColonies(false, items), name)
		x, err := f.Bytes()
		require.NoError(t, err)
		require.NoError(t, orders.Check(x, m), name)
		list, err := parser.FileData(x).BlockList()
		require.NoError(t, err)
		found := 0
		for _, b := range list {
			if b, ok := b.(blocks.SaveAndSubmitBlock); ok {
				found++
				assert.Equal(t, items, b.ZipProd.Items, name)
				assert.Len(t, b.ZipProd.RawBytes, 2+2*len(items), name)
			}
		}
		assert.Equal(t, 1, found, name)
	}
}
