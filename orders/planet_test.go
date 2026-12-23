package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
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
