package store

import (
	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

// starbasePopulation is how many colonists (in hundreds) of an Alternate Reality race live in each starbase:
// rglPopMac in the source of Stars!.
var starbasePopulation = map[int]int{
	data.HullOrbitalFort:  2500,
	data.HullSpaceDock:    5000,
	data.HullSpaceStation: 10000,
	data.HullUltraStation: 20000,
	data.HullDeathStar:    30000,
}

// This file contains planet-related calculations for population, factories, mines, and defenses.
// These calculations replicate the original Stars! game formulas.

// MaxPopulation calculates the maximum population a planet can support for a given race.
// Returns the value in actual colonists (same scale as PlanetEntity.Population).
// This replicates PLANET::CalcPlanetMaxPop at MEMORY_PLANET:0x7096.
func (gs *GameStore) MaxPopulation(planet *PlanetEntity, player *PlayerEntity) int {
	prt := player.PRT

	var maxPop int // in file units
	if prt == blocks.PRTAlternateReality {
		// These races only live in their own starbases
		if planet.Owner != player.PlayerNumber || !planet.HasStarbase {
			return 0
		}
		design, ok := gs.StarbaseDesign(player.PlayerNumber, planet.StarbaseDesign)
		if !ok {
			return 0
		}
		maxPop = starbasePopulation[design.HullId]
	} else {
		pctDesire := gs.PctPlanetDesirability(planet, player)
		if pctDesire < 5 {
			maxPop = 500 // Minimum for barely habitable planets
		} else {
			maxPop = pctDesire * 100 // 100 file units per % desirability
		}
		switch prt {
		case blocks.PRTHyperExpansion: // -50% capacity
			maxPop -= maxPop / 2
		case blocks.PRTJackOfAllTrades: // +20% capacity
			maxPop += maxPop / 5
		}
	}

	// LRT Modifier: OBRM (Only Basic Remote Mining) = +10%
	if player.HasLRT(blocks.LRTOnlyBasicRemoteMining) {
		maxPop += maxPop / 10
	}

	// Convert from file units (100s of colonists) to actual colonists
	return maxPop * 100
}

// MaxFactories calculates the maximum number of factories a planet can support.
// This replicates PLANET::CMaxFactories at MEMORY_PLANET:0x755c.
//
// Formula: maxFactories = max(10, (MaxPopulation × FactoriesOperate) / 10000)
// Where MaxPopulation is in actual colonists and FactoriesOperate is per 10k colonists.
func (gs *GameStore) MaxFactories(planet *PlanetEntity, player *PlayerEntity) int {
	// AR races can't have factories
	if player.PRT == blocks.PRTAlternateReality {
		return 0
	}

	// Get max population for this planet (in actual colonists)
	maxPop := gs.MaxPopulation(planet, player)

	// Get race's "factories per 10k colonists" setting
	factoriesOperate := player.Production.FactoriesOperate

	// Calculate max factories based on max population
	// maxPop is in actual colonists, factoriesOperate is per 10k colonists
	maxFactories := maxPop * factoriesOperate / 10000

	// Minimum of 10 factories
	if maxFactories < 10 {
		maxFactories = 10
	}

	return maxFactories
}

// MaxDefenses calculates the absolute maximum defenses based on planet habitability.
// This replicates CMaxDefenses (FUN_1048_5714) from the original game.
//
// Formula: clamp(habitability% * 4, 10, 100)
// AR races return 0 (no planetary defenses).
func (gs *GameStore) MaxDefenses(planet *PlanetEntity, player *PlayerEntity) int {
	// AR races can't have planetary defenses
	if player.PRT == blocks.PRTAlternateReality {
		return 0
	}

	// Get habitability percentage for this planet/race combination
	habitability := gs.PctPlanetDesirability(planet, player)

	// Calculate max defenses: habitability * 4, clamped to [10, 100]
	maxDef := habitability * 4
	if maxDef < 10 {
		maxDef = 10
	}
	if maxDef > 100 {
		maxDef = 100
	}

	return maxDef
}

// MaxOperableDefenses calculates the population-limited defenses that can actually operate.
// This replicates CMaxOperableDefenses (FUN_1048_5768) from the original game.
//
// Formula: min(MaxDefenses, min(1000, (population_in_file_units + 24) / 25))
// Where population_in_file_units = actual_colonists / 100
//
// AR races return 0 (no planetary defenses).
func (gs *GameStore) MaxOperableDefenses(planet *PlanetEntity, player *PlayerEntity) int {
	// AR races can't have planetary defenses
	if player.PRT == blocks.PRTAlternateReality {
		return 0
	}

	// Get habitability-based maximum
	maxDef := gs.MaxDefenses(planet, player)

	// Calculate population-based limit
	// Population in entity is actual colonists, file uses 100s of colonists
	popInFileUnits := int(planet.Population / 100)
	popLimit := (popInFileUnits + 24) / 25

	// Cap population limit at 1000
	if popLimit > 1000 {
		popLimit = 1000
	}

	// Return the minimum of habitability limit and population limit
	if maxDef < popLimit {
		return maxDef
	}
	return popLimit
}
