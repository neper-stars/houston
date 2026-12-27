package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRaceTraits_CanUsePlanetary(t *testing.T) {
	count := func(r RaceTraits) (usable int) {
		for id := range DefenseGenesisDevice + 2 {
			if r.CanUsePlanetary(id) {
				usable++
			}
		}
		return usable
	}
	assert.Equal(t, 14, count(RaceTraits{PRT: prtHE}))
	assert.Equal(t, 10, count(RaceTraits{PRT: prtHE, LRT: 1 << LRTIndexNAS}), "no penetrating scanner")
	assert.Equal(t, 11, count(RaceTraits{PRT: prtWM}), "only the first defenses")
	assert.Equal(t, 0, count(RaceTraits{PRT: prtAR}))
	assert.Equal(t, 1, count(RaceTraits{PRT: prtAR, MTItems: MTGenesisDevice}))
}

func TestRaceTraits_CanUseTerraformer(t *testing.T) {
	all := RaceTraits{LRT: 1 << LRTIndexTT}
	assert.True(t, all.CanUseTerraformer(TerraformTotal30))
	assert.False(t, RaceTraits{}.CanUseTerraformer(TerraformTotal30))
	assert.True(t, RaceTraits{}.CanUseTerraformer(TerraformGravity3))
	assert.False(t, all.CanUseTerraformer(0))
}
