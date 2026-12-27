package store_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/store"
)

// What the original game shows for these planets.
func TestTerraformedHabitabilityValue_OriginalGame(t *testing.T) {
	for name, tt := range map[string]struct {
		file               string
		player, planet     int
		value, terraformed int
	}{
		// "Value: 69% (76%)" in scenario-map/game-screen2.png
		"Sparta": {file: "scenario-map/game.m1", player: 0, planet: 12, value: 69, terraformed: 76},
		// "With terraforming, your colonists will grow by up to 2.70% per year if you
		// colonize Sea Squared", for a race that grows by 15%: 18% of it. The game
		// only says this when the planet has no positive value yet.
		"Sea Squared": {file: "scenario-new-terraformable-found/game.m2", player: 1, planet: 506, value: -1, terraformed: 18},
		// "Value: 8% (22%)" in found-new-terraformable-planet.png
		"LGM 3": {file: "scenario-new-terraformable-found/game.m2", player: 1, planet: 482, value: 8, terraformed: 22},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile("../testdata/" + tt.file)
			require.NoError(t, err)
			gs := store.New()
			require.NoError(t, gs.AddFile(tt.file, raw))
			player, ok := gs.Player(tt.player)
			require.True(t, ok)
			planet, ok := gs.Planet(tt.planet)
			require.True(t, ok)
			before := planet.Environment()
			assert.Equal(t, tt.value, planet.HabitabilityValue(gs, player))
			assert.Equal(t, tt.terraformed, planet.TerraformedHabitabilityValue(gs, player))
			assert.Equal(t, before, planet.Environment(), "the planet must not change")
		})
	}
}

// "Your colonists will grow by up to ... per year if you colonize ...": the messages
// of the game about new planets, from the screens in testdata.
func TestFoundPlanets_OriginalGame(t *testing.T) {
	const rounding = 0.001 // of the floats: the game shows two exact decimals
	gs := store.New()
	for _, name := range []string{"game.xy", "game.m1"} {
		raw, err := os.ReadFile("../testdata/scenario-message-complex/batch2/" + name)
		require.NoError(t, err)
		require.NoError(t, gs.AddFile(name, raw))
	}
	player, ok := gs.Player(0)
	require.True(t, ok)
	growth := map[string][2]float64{}
	for _, p := range gs.AllPlanets() {
		if p.CanSeeEnvironment() {
			rate := float64(player.GrowthRate) / 100
			growth[p.Name] = [2]float64{rate * float64(p.HabitabilityValue(gs, player)), rate * float64(p.TerraformedHabitabilityValue(gs, player))}
		}
	}
	require.Contains(t, growth, "Astair")
	assert.LessOrEqual(t, growth["Astair"][0], 0.0, "not habitable yet")
	assert.InDelta(t, 9.20, growth["Astair"][1], rounding, "with terraforming")
	require.Contains(t, growth, "Sphere")
	assert.InDelta(t, 3.80, growth["Sphere"][0], rounding, "habitable")
}

func TestTerraformAbility(t *testing.T) {
	for name, tt := range map[string]struct {
		lrt  uint16
		tech store.TechLevels
		want store.Environment
	}{
		"no technology": {},
		"total terraforming needs no technology": {
			lrt:  blocks.LRTTotalTerraforming,
			want: store.Environment{Gravity: 3, Temperature: 3, Radiation: 3},
		},
		"each factor has its field": {
			tech: store.TechLevels{Propulsion: 5, Energy: 10, Weapons: 1, Biotech: 3},
			want: store.Environment{Gravity: 7, Temperature: 11, Radiation: 3},
		},
		"the best of both": {
			lrt:  blocks.LRTTotalTerraforming,
			tech: store.TechLevels{Propulsion: 16, Biotech: 9},
			want: store.Environment{Gravity: 15, Temperature: 10, Radiation: 10},
		},
		"biotechnology alone is not enough without the trait": {tech: store.TechLevels{Biotech: 25}},
	} {
		t.Run(name, func(t *testing.T) {
			player := &store.PlayerEntity{LRT: tt.lrt, Tech: tt.tech}
			assert.Equal(t, tt.want, player.TerraformAbility())
		})
	}
}

func TestTerraformedEnvironment(t *testing.T) {
	// Gravity +-7
	player := &store.PlayerEntity{
		Tech: store.TechLevels{Propulsion: 5, Biotech: 2},
		Hab: blocks.Habitability{
			GravityCenter: 50, GravityLow: 30, GravityHigh: 70,
			TemperatureCenter: 255, RadiationCenter: 255,
		},
	}
	for name, tt := range map[string]struct {
		current, original, want int
	}{
		"up":                             {current: 30, original: 30, want: 37},
		"down":                           {current: 70, original: 70, want: 63},
		"stops at the ideal from below":  {current: 46, original: 46, want: 50},
		"stops at the ideal from above":  {current: 55, original: 55, want: 50},
		"already ideal":                  {current: 50, original: 40, want: 50},
		"counts from the original value": {current: 34, original: 30, want: 37},
		"already at the limit":           {current: 37, original: 30, want: 37},
		"beyond the limit":               {current: 40, original: 30, want: 40},
	} {
		t.Run(name, func(t *testing.T) {
			planet := &store.PlanetEntity{Gravity: tt.current, OrigGravity: tt.original, IsTerraformed: tt.current != tt.original, Temperature: 10, Radiation: 90}
			assert.Equal(t, store.Environment{Gravity: tt.want, Temperature: 10, Radiation: 90}, planet.TerraformedEnvironment(player))
		})
	}
}
