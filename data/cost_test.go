package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTruePartCost(t *testing.T) {
	all := func(level int) TechRequirements {
		return TechRequirements{Energy: level, Weapons: level, Propulsion: level, Construction: level, Electronics: level, Biotech: level}
	}
	// Stargate 100/250 costs 400 resources, 100 Ironium, 40 Boranium and 40 Germanium at Propulsion 5 and Construction 5
	const stargate = 1
	for name, tc := range map[string]struct {
		race     RaceTraits
		category uint16
		id       int
		have     TechRequirements
		want     Cost
	}{
		"just learned":        {RaceTraits{PRT: 9}, SlotOrbital, stargate, all(5), Cost{400, 100, 40, 40}},
		"the closest level":   {RaceTraits{PRT: 9}, SlotOrbital, stargate, TechRequirements{Propulsion: 26, Construction: 7}, Cost{368, 92, 37, 37}},
		"the most":            {RaceTraits{PRT: 9}, SlotOrbital, stargate, all(26), Cost{100, 25, 10, 10}},
		"bleeding edge":       {RaceTraits{PRT: 9, LRT: 1 << LRTIndexBET}, SlotOrbital, stargate, all(5), Cost{800, 200, 80, 80}},
		"bleeding edge, more": {RaceTraits{PRT: 9, LRT: 1 << LRTIndexBET}, SlotOrbital, stargate, all(26), Cost{80, 20, 8, 8}},
		"own stargates":       {RaceTraits{PRT: prtIT}, SlotOrbital, stargate, all(5), Cost{300, 75, 30, 30}},
		"own weapons":         {RaceTraits{PRT: prtWM}, SlotTorpedo, 1, all(0), Cost{4, 7, 3, 3}},
		"peaceful":            {RaceTraits{PRT: prtIS}, SlotTorpedo, 1, all(0), Cost{6, 11, 3, 3}},
		"cheap engines":       {RaceTraits{PRT: 9, LRT: 1 << LRTIndexCE}, SlotEngine, EngineQuickJump5, all(0), Cost{2, 2, 0, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			cost, ok := tc.race.TruePartCost(tc.category, tc.id, tc.have)
			assert.True(t, ok)
			assert.Equal(t, tc.want, cost)
		})
	}

	_, ok := RaceTraits{}.TruePartCost(SlotEngine, 99, all(26))
	assert.False(t, ok)
	hull, ok := RaceTraits{}.TrueHullCost(HullSmallFreighter, all(0))
	assert.True(t, ok)
	assert.Equal(t, Cost{20, 12, 0, 17}, hull)
}
