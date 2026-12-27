package store

import (
	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

// Environment is the conditions on a planet, each on the internal scale (0-100).
type Environment struct {
	Gravity     int
	Temperature int
	Radiation   int
}

// TerraformAbility returns how far the player can move each factor from its
// original value, with their present technology. Total terraforming needs the
// lesser race trait, and applies to a factor when nothing better exists for it.
func (p *PlayerEntity) TerraformAbility() Environment {
	var ability Environment
	for _, t := range data.Terraformers {
		if !t.Tech.CanBuildWith(p.Tech) {
			continue
		}
		switch t.TerraformType {
		case "Total":
			if p.HasLRT(blocks.LRTTotalTerraforming) {
				ability.Gravity = max(ability.Gravity, t.TerraformRate)
				ability.Temperature = max(ability.Temperature, t.TerraformRate)
				ability.Radiation = max(ability.Radiation, t.TerraformRate)
			}
		case "Gravity":
			ability.Gravity = max(ability.Gravity, t.TerraformRate)
		case "Temp":
			ability.Temperature = max(ability.Temperature, t.TerraformRate)
		case "Radiation":
			ability.Radiation = max(ability.Radiation, t.TerraformRate)
		}
	}
	return ability
}

// Environment returns the present conditions on the planet.
func (p *PlanetEntity) Environment() Environment {
	return Environment{Gravity: p.Gravity, Temperature: p.Temperature, Radiation: p.Radiation}
}

// OriginalEnvironment returns the conditions before any terraforming.
func (p *PlanetEntity) OriginalEnvironment() Environment {
	if !p.IsTerraformed {
		return p.Environment()
	}
	return Environment{Gravity: p.OrigGravity, Temperature: p.OrigTemperature, Radiation: p.OrigRadiation}
}

// TerraformedEnvironment returns the best conditions that the player can give to
// the planet with their present technology.
func (p *PlanetEntity) TerraformedEnvironment(player *PlayerEntity) Environment {
	best, original, ability, hab := p.Environment(), p.OriginalEnvironment(), player.TerraformAbility(), &player.Hab
	if !hab.IsGravityImmune() {
		best.Gravity = terraform(best.Gravity, original.Gravity, ability.Gravity, hab.GravityCenter)
	}
	if !hab.IsTemperatureImmune() {
		best.Temperature = terraform(best.Temperature, original.Temperature, ability.Temperature, hab.TemperatureCenter)
	}
	if !hab.IsRadiationImmune() {
		best.Radiation = terraform(best.Radiation, original.Radiation, ability.Radiation, hab.RadiationCenter)
	}
	return best
}

// Terraforming never moves a factor to the ends of the internal scale (0-100).
const (
	minTerraformed = 1
	maxTerraformed = 99
)

// terraform moves a factor towards the ideal of the race. The limit counts from
// the original value, not from the present one.
// From FCanTerraformLppl and PctPlanetOptValue of the original.
func terraform(current, original, ability, ideal int) int {
	switch {
	case ability == 0:
		return current
	case current > ideal:
		if limit := original - ability; limit < current {
			return max(limit, minTerraformed, ideal)
		}
	case current < ideal:
		if limit := original + ability; limit > current {
			return min(limit, maxTerraformed, ideal)
		}
	}
	return current
}

// TerraformedHabitabilityValue returns what HabitabilityValue would be after all
// the terraforming that the player can do with their present technology. The game
// shows it between parentheses in the summary of a planet, when it is better.
func (p *PlanetEntity) TerraformedHabitabilityValue(gs *GameStore, player *PlayerEntity) int {
	best := p.TerraformedEnvironment(player)
	terraformed := *p
	terraformed.Gravity, terraformed.Temperature, terraformed.Radiation = best.Gravity, best.Temperature, best.Radiation
	return gs.PctPlanetDesirability(&terraformed, player)
}
