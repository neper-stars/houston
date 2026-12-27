package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

func TestDesignScannerRanges(t *testing.T) {
	scanner := func(id, count int) blocks.DesignSlot {
		return blocks.DesignSlot{Category: blocks.ItemCategoryScanner, ItemId: id - 1, Count: count}
	}
	jack := &PlayerEntity{PRT: blocks.PRTJackOfAllTrades}
	jack.Tech.Electronics = 10
	short := &PlayerEntity{PRT: blocks.PRTJackOfAllTrades, LRT: data.GetLRTByCode("NAS").Bitmask}
	short.Tech.Electronics = 10
	other := &PlayerEntity{PRT: blocks.PRTHyperExpansion}

	for name, test := range map[string]struct {
		hull                int
		slots               []blocks.DesignSlot
		player              *PlayerEntity
		normal, penetrating int
	}{
		"nothing":               {data.HullFrigate, nil, other, 0, 0},
		"one":                   {data.HullFrigate, []blocks.DesignSlot{scanner(data.ScannerRhino, 1)}, other, 50, 0},
		"sixteen see twice":     {data.HullFrigate, []blocks.DesignSlot{scanner(data.ScannerRhino, 16)}, other, 100, 0},
		"built in":              {data.HullScout, nil, jack, 200, 100},
		"not in this hull":      {data.HullCruiser, nil, jack, 0, 0},
		"built in and equipped": {data.HullScout, []blocks.DesignSlot{scanner(data.ScannerDolphin, 1)}, jack, 250, 118},
		"no advanced scanners":  {data.HullScout, nil, short, 400, 100},
		"hidden in a shield":    {data.HullCruiser, []blocks.DesignSlot{{Category: blocks.ItemCategoryShield, ItemId: data.ShieldLangstonShell - 1, Count: 1}}, other, 50, 25},
		"hidden in an armor":    {data.HullCruiser, []blocks.DesignSlot{{Category: blocks.ItemCategoryArmor, ItemId: data.ArmorMegaPolyShell - 1, Count: 1}}, other, 80, 40},
		"hidden in a weapon":    {data.HullCruiser, []blocks.DesignSlot{{Category: blocks.ItemCategoryBeamWeapon, ItemId: data.BeamMultiContainedMunition - 1, Count: 1}}, other, 150, 75},
	} {
		t.Run(name, func(t *testing.T) {
			d := &DesignEntity{HullId: test.hull, designBlock: &blocks.DesignBlock{HullId: test.hull, Slots: test.slots}}
			normal, penetrating := d.ScannerRangesFor(test.player)
			assert.Equal(t, test.normal, normal, "normal")
			assert.Equal(t, test.penetrating, penetrating, "penetrating")
		})
	}
}

func TestPlanetScannerRanges(t *testing.T) {
	best := data.TechRequirements{Energy: 26, Weapons: 26, Propulsion: 26, Construction: 26, Electronics: 26, Biotech: 26}
	nas := data.GetLRTByCode("NAS").Bitmask
	for name, test := range map[string]struct {
		prt                 int
		lrt                 uint16
		starbase            int
		normal, penetrating int
	}{
		"best scanner":                       {blocks.PRTHyperExpansion, 0, data.HullSpaceStation, 620, 310},
		"no advanced scanners":               {blocks.PRTHyperExpansion, nas, data.HullSpaceStation, 560, 0},
		"alternate reality":                  {blocks.PRTAlternateReality, 0, data.HullSpaceStation, 316, 0},
		"alternate reality, ultra station":   {blocks.PRTAlternateReality, 0, data.HullUltraStation, 316, 158},
		"alternate reality without advanced": {blocks.PRTAlternateReality, nas, data.HullUltraStation, 446, 0},
	} {
		t.Run(name, func(t *testing.T) {
			gs := New()
			player := &PlayerEntity{PRT: test.prt, LRT: test.lrt, Tech: best}
			player.meta.Key = EntityKey{Type: EntityTypePlayer}
			gs.Players.Add(player)
			design := &DesignEntity{IsStarbase: true, HullId: test.starbase}
			design.meta.Key = EntityKey{Type: EntityTypeStarbaseDesign}
			gs.Designs.Add(design)
			p := &PlanetEntity{Population: 1000000, HasInstallations: true, HasStarbase: true}
			normal, penetrating := p.GetScannerRanges(gs)
			assert.Equal(t, test.normal, normal, "normal")
			assert.Equal(t, test.penetrating, penetrating, "penetrating")
		})
	}
}
