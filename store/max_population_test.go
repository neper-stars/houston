package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

func TestMaxPopulation_AlternateReality(t *testing.T) {
	for name, test := range map[string]struct {
		hull     int
		lrt      uint16
		starbase bool
		want     int
	}{
		"no starbase":              {data.HullDeathStar, 0, false, 0},
		"orbital fort":             {data.HullOrbitalFort, 0, true, 250_000},
		"space dock":               {data.HullSpaceDock, 0, true, 500_000},
		"space station":            {data.HullSpaceStation, 0, true, 1_000_000},
		"ultra station":            {data.HullUltraStation, 0, true, 2_000_000},
		"death star":               {data.HullDeathStar, 0, true, 3_000_000},
		"only basic remote mining": {data.HullDeathStar, blocks.LRTOnlyBasicRemoteMining, true, 3_300_000},
	} {
		t.Run(name, func(t *testing.T) {
			gs := New()
			design := &DesignEntity{IsStarbase: true, HullId: test.hull}
			design.meta.Key = EntityKey{Type: EntityTypeStarbaseDesign}
			gs.Designs.Add(design)
			p := &PlanetEntity{HasStarbase: test.starbase}
			assert.Equal(t, test.want, gs.MaxPopulation(p, &PlayerEntity{PRT: blocks.PRTAlternateReality, LRT: test.lrt}))
		})
	}
}
