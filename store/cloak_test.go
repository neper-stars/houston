package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

func TestFleet_MassAndCloak(t *testing.T) {
	gs := New()
	add := func(number, hull int, slots ...blocks.DesignSlot) *DesignEntity {
		d := &DesignEntity{HullId: hull, designBlock: &blocks.DesignBlock{Slots: slots}}
		d.meta.Key = EntityKey{Type: EntityTypeDesign, Number: number}
		gs.Designs.Add(d)
		return d
	}
	cloaked := add(0, data.HullScout, blocks.DesignSlot{Category: blocks.ItemCategoryElectrical, ItemId: data.ElecStealthCloak - 1, Count: 1})
	plain := add(1, data.HullDestroyer)
	hull := func(id int) int { return data.Hulls[id].Mass }
	assert.Equal(t, hull(data.HullScout)+data.GetElectrical(data.ElecStealthCloak).Mass, cloaked.Mass())
	assert.Equal(t, hull(data.HullDestroyer), plain.Mass())

	fleet := &FleetEntity{ShipTypes: 1}
	fleet.ShipCounts[0] = 2
	assert.Equal(t, 35, fleet.CloakPercent(gs), "70 units per kT, whatever the number of ships")

	// The mass of other ships and of the cargo dilutes the units
	fleet.ShipTypes, fleet.ShipCounts[1] = 3, 1
	fleet.ironium, fleet.population = 10, 500
	mass := 2*cloaked.Mass() + plain.Mass() + 15
	assert.Equal(t, int64(mass), fleet.GetTotalMass(gs))
	assert.Equal(t, 70*2*cloaked.Mass()/mass/2, fleet.CloakPercent(gs))
}

func TestCloakCurve(t *testing.T) {
	for units, percent := range map[int]int{0: 0, 100: 50, 101: 50, 108: 51, 300: 75, 324: 76, 612: 88, 1123: 95, 1124: 96, 1379: 96, 1380: 97, 1611: 97, 1612: 98, 9999: 98} {
		assert.Equal(t, percent, cloakCurve(units), units)
	}
}
