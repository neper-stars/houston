package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

var laser = orders.Part{Category: blocks.ItemCategoryBeamWeapon, ID: data.BeamLaser, Count: 1}

func scoutWith(name string, engine int, third orders.Part) orders.Design {
	return orders.Design{Name: name, Hull: data.HullScout, Parts: []orders.Part{
		{Category: blocks.ItemCategoryEngine, ID: engine, Count: 1},
		{Category: blocks.ItemCategoryScanner, ID: data.ScannerBat, Count: 1},
		third,
	}}
}

func fort(name string) orders.Design {
	return orders.Design{Name: name, Hull: data.HullOrbitalFort, Picture: 1, Parts: []orders.Part{
		{},
		{Category: blocks.ItemCategoryBeamWeapon, ID: data.BeamLaser, Count: 12},
		{Category: blocks.ItemCategoryArmor, ID: data.ArmorTritanium, Count: 2},
	}}
}

func TestDesigns_Refused(t *testing.T) {
	f := startOrders(t)
	const quickJump = data.EngineQuickJump5
	twoLasers := laser
	twoLasers.Count = 2
	withoutEngine := scoutWith("x", quickJump, laser)
	withoutEngine.Parts[0] = orders.Part{}
	for name, d := range map[string]orders.Design{
		"tech":            scoutWith("x", data.EngineTransStar10, laser),
		"race":            scoutWith("x", data.EngineSettlersDelight, laser),
		"count":           scoutWith("x", quickJump, twoLasers),
		"category":        scoutWith("x", quickJump, orders.Part{Category: blocks.ItemCategoryBomb, ID: 1, Count: 1}),
		"unknown part":    scoutWith("x", quickJump, orders.Part{Category: blocks.ItemCategoryBeamWeapon, ID: 99, Count: 1}),
		"no engine":       withoutEngine,
		"no name":         scoutWith("", quickJump, laser),
		"hull tech":       {Name: "x", Hull: data.HullNubian},
		"hull race":       {Name: "x", Hull: data.HullFuelTransport},
		"unknown hull":    {Name: "x", Hull: 99},
		"starbase number": fort("x"),
	} {
		assert.ErrorIs(t, f.CreateDesign(12, d), orders.ErrInvalidOrder, name)
	}
	good := scoutWith("x", quickJump, laser)
	assert.ErrorIs(t, f.CreateDesign(scout, good), orders.ErrInvalidOrder, "number in use")
	assert.ErrorIs(t, f.ChangeDesign(scout, good), orders.ErrInvalidOrder, "already built")
	assert.ErrorIs(t, f.ChangeDesign(12, good), orders.ErrInvalidOrder, "no such design")
	assert.ErrorIs(t, f.DeleteDesign(12, false), orders.ErrInvalidOrder, "no such design")
	assert.Zero(t, f.Len(), "refused orders must not be written")
	assert.NoError(t, f.CreateDesign(12, good))
}

func TestEngine_Designs(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.CreateDesign(6, scoutWith("First Try", data.EngineQuickJump5, orders.Part{})))
		require.NoError(t, f.ChangeDesign(6, scoutWith("Pirate", data.EngineLongHump6, laser)))
		require.NoError(t, f.CreateDesign(7, scoutWith("Mistake", data.EngineQuickJump5, laser)))
		require.NoError(t, f.DeleteDesign(7, false))
		require.NoError(t, f.DeleteDesign(scout, false))
		require.NoError(t, f.CreateDesign(1, fort("Bastion")))
		require.NoError(t, f.Production(homeworld, []blocks.QueueItem{
			{ItemId: 6, Count: 1, ItemType: blocks.ProductionItemTypeCustom},
		}))
	})

	pirate, ok := gs.Design(me, 6)
	require.True(t, ok)
	assert.Equal(t, "Pirate", pirate.Name)
	assert.Equal(t, data.HullScout, pirate.HullId)
	assert.Equal(t, []int{data.EngineLongHump6, data.ScannerBat, data.BeamLaser}, partIDs(pirate))
	block, ok := pirate.RawBlocks()[0].(blocks.DesignBlock)
	require.True(t, ok)
	assert.Equal(t, 20, block.Armor)
	assert.EqualValues(t, 1, block.TotalBuilt, "a new design can be built the same turn")

	_, ok = gs.Design(me, 7)
	assert.False(t, ok)
	_, ok = gs.Design(me, scout)
	assert.False(t, ok)
	ships := map[int]int{} // by design
	for _, fleet := range gs.FleetsByOwner(me) {
		for design, count := range fleet.ShipCounts {
			ships[design] += count
		}
	}
	assert.Equal(t, 1, ships[6], "the new ship")
	assert.Zero(t, ships[scout], "ships are destroyed with their design")
	assert.Equal(t, 1, ships[destroyer])

	bastion, ok := gs.StarbaseDesign(me, 1)
	require.True(t, ok)
	assert.Equal(t, "Bastion", bastion.Name)
	assert.Equal(t, []int{data.BeamLaser, data.ArmorTritanium}, partIDs(bastion))
}

func partIDs(d *store.DesignEntity) []int {
	var ids []int
	for _, item := range d.EquippedItems() {
		ids = append(ids, item.ItemID)
	}
	return ids
}
