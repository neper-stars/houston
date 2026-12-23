package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRaceTraits_CanUse(t *testing.T) {
	joat := RaceTraits{PRT: 9}
	assert.True(t, joat.CanUseHull(HullDestroyer))
	assert.True(t, joat.CanUseHull(HullSuperFuelXport))
	assert.False(t, joat.CanUseHull(HullFuelTransport))
	assert.False(t, joat.CanUseHull(HullSpaceDock))
	assert.False(t, joat.CanUseHull(99))
	assert.True(t, joat.CanUsePart(SlotEngine, EngineQuickJump5))
	assert.False(t, joat.CanUsePart(SlotEngine, EngineSettlersDelight))
	assert.False(t, joat.CanUsePart(SlotEngine, EngineFuelMizer))
	assert.False(t, joat.CanUsePart(SlotEngine, 99))

	thrifty := RaceTraits{PRT: 9, LRT: 1<<LRTIndexIFE | 1<<LRTIndexISB}
	assert.True(t, thrifty.CanUsePart(SlotEngine, EngineGalaxyScoop))
	assert.True(t, thrifty.CanUseHull(HullSpaceDock))
	thrifty.LRT |= 1 << LRTIndexNRSE
	assert.False(t, thrifty.CanUsePart(SlotEngine, EngineGalaxyScoop))

	assert.False(t, joat.CanUsePart(SlotMechanical, MechJumpGate))
	joat.MTItems = MTJumpGate
	assert.True(t, joat.CanUsePart(SlotMechanical, MechJumpGate))
}

// The keys of the rules must be existing hulls and parts.
func TestAvailabilityRules_Exist(t *testing.T) {
	for id := range hullRules {
		assert.NotNil(t, GetHull(id), "hull %d", id)
	}
	for category, rules := range partRules {
		for id := range rules {
			_, ok := PartTech(category, id)
			assert.True(t, ok, "category %#x part %d", category, id)
		}
	}
}
