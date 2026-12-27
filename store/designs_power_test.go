package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

func designOf(hull int, slots ...blocks.DesignSlot) *DesignEntity {
	return &DesignEntity{HullId: hull, designBlock: &blocks.DesignBlock{HullId: hull, Slots: slots}}
}

func slotOf(category uint16, id, count int) blocks.DesignSlot {
	return blocks.DesignSlot{Category: category, ItemId: id - 1, Count: count}
}

// The numbers are those of LComputePower.
func TestCombatPower(t *testing.T) {
	engine := slotOf(blocks.ItemCategoryEngine, data.EngineTransStar10, 2) // a cruiser goes at 5: 10 - 4 - 120/70/2
	power := func(slots ...blocks.DesignSlot) int {
		return designOf(data.HullCruiser, append([]blocks.DesignSlot{engine}, slots...)...).GetCombatPower()
	}
	beam := func(id, count int) blocks.DesignSlot { return slotOf(blocks.ItemCategoryBeamWeapon, id, count) }
	const speed = 2 // 6 squares, 2 more than the usual ones: +20%
	with := func(beams int) int { return beams + beams*speed/10 }

	assert.Equal(t, with(31*2*5/4), power(beam(data.BeamGatlingGun, 2)), "a gatling is not worth less")
	assert.Equal(t, with(82*2*6/4/3), power(beam(data.BeamPulsedSapper, 2)), "a sapper is worth a third")
	assert.Equal(t, with(26*4/4*121/100), power(beam(data.BeamYakimoraLightPhaser, 1), slotOf(blocks.ItemCategoryElectrical, data.ElecEnergyCapacitor, 2)))
	assert.Equal(t, 5*4*2/2, power(slotOf(blocks.ItemCategoryTorpedo, data.TorpedoAlpha, 4)))
}

func TestFuelOfAntiMatterGenerators(t *testing.T) {
	d := designOf(data.HullSmallFreighter, slotOf(blocks.ItemCategoryElectrical, data.ElecAntiMatterGenerator, 1))
	assert.Equal(t, 130+200, d.GetFuelCapacity())
}

func TestLayouts(t *testing.T) {
	for _, hull := range data.Hulls {
		layout := hull.Layout()
		assert.Len(t, layout.Slots, len(hull.Slots), hull.Name)
		assert.Equal(t, hull.CargoCapacity > 0, layout.Hold.Width > 0, hull.Name)
	}
}
