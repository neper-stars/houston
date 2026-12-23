package data

import "testing"

// Fuel used in one year by fleets of real games (2.6 JRC4), for races with
// Improved Fuel Efficiency: 15% less, rounded up.
func TestEngines_FuelOfScoops(t *testing.T) {
	for _, c := range []struct {
		engine, warp, mass int
		used               int // mg
	}{
		{EngineSubGalacticFuelScoop, 9, 177, 232},
		{EngineTransGalacticFuelScoop, 7, 234, 43},
		{EngineTransGalacticFuelScoop, 8, 237, 65},
		{EngineTransGalacticSuperScoop, 8, 186, 34},
		{EngineTransGalacticSuperScoop, 9, 276, 86},
		{EngineTransGalacticMizerScoop, 9, 255, 62},
		{EngineTransGalacticMizerScoop, 10, 255, 92},
		{EngineRadiatingHydroRamScoop, 8, 234, 239},
	} {
		perMg := (GetEngine(c.engine).FuelPerMg[c.warp]*85 + 99) / 100
		used := (c.mass*perMg*c.warp*c.warp + 18_000) / 20_000
		if used != c.used {
			t.Errorf("%s at warp %d: %d mg instead of %d", GetEngine(c.engine).Name, c.warp, used, c.used)
		}
	}
}

// A scoop uses no fuel up to its free speed.
func TestEngines_FreeSpeed(t *testing.T) {
	for _, e := range Engines {
		if e.FreeSpeed == 0 {
			continue
		}
		for warp := 0; warp <= e.FreeSpeed; warp++ {
			if e.FuelPerMg[warp] != 0 {
				t.Errorf("%s uses fuel at warp %d", e.Name, warp)
			}
		}
	}
}
