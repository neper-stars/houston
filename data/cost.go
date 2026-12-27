package data

// A race pays less for what is under its tech levels: 4% a level, 5% with Bleeding Edge Technology.
const (
	maxExcessLevels      = 19
	discountPerLevel     = 4
	maxDiscount          = 75
	discountPerLevelBET  = 5
	maxDiscountBET       = 80
	noTechLevelsRequired = 100
)

// PartCost returns the cost of a part before what a race pays more or less for it. The category is one of the
// Slot constants and part IDs start at 1. It returns false if there is no such part.
func PartCost(category uint16, id int) (Cost, bool) {
	switch category {
	case SlotEngine:
		if p := GetEngine(id); p != nil {
			return p.Cost, true
		}
	case SlotScanner:
		if p := GetScanner(id); p != nil {
			return p.Cost, true
		}
	case SlotShield:
		if p := GetShield(id); p != nil {
			return p.Cost, true
		}
	case SlotArmor:
		if p := GetArmor(id); p != nil {
			return p.Cost, true
		}
	case SlotBeamWeapon:
		if p := GetBeamWeapon(id); p != nil {
			return p.Cost, true
		}
	case SlotTorpedo:
		if p := GetTorpedo(id); p != nil {
			return p.Cost, true
		}
	case SlotBomb:
		if p := GetBomb(id); p != nil {
			return p.Cost, true
		}
	case SlotMining:
		if p := GetMiningRobot(id); p != nil {
			return p.Cost, true
		}
	case SlotMineLayer:
		if p := GetMineLayer(id); p != nil {
			return p.Cost, true
		}
	case SlotOrbital:
		if p := GetOrbital(id); p != nil {
			return p.Cost, true
		}
	case SlotElectrical:
		if p := GetElectrical(id); p != nil {
			return p.Cost, true
		}
	case SlotMechanical:
		if p := GetMechanical(id); p != nil {
			return p.Cost, true
		}
	}
	return Cost{}, false
}

// TruePartCost returns what a race with these tech levels pays for a part, see PartCost.
// It is GetTruePartCost of the original.
func (r RaceTraits) TruePartCost(category uint16, id int, have TechRequirements) (Cost, bool) {
	cost, ok := PartCost(category, id)
	if !ok {
		return Cost{}, false
	}
	need, _ := PartTech(category, id)
	excess := excessLevels(need, have)
	cost = r.miniaturized(cost, excess)
	switch {
	case category == SlotOrbital && Orbitals[id].IsStargate && r.PRT == prtIT:
		cost = cost.each(func(c int) int { return c - c/4 })
	case category&(SlotBeamWeapon|SlotTorpedo|SlotBomb) != 0 && r.PRT == prtWM:
		cost = cost.each(func(c int) int { return c - c/4 })
	case category&(SlotBeamWeapon|SlotTorpedo|SlotBomb) != 0 && r.PRT == prtIS:
		cost = cost.each(func(c int) int { return c + c/4 })
	case category == SlotEngine && r.has(LRTIndexCE):
		cost = cost.each(func(c int) int { return c - c/2 })
	}
	return r.bleedingEdge(cost, need, excess), true
}

// TrueHullCost returns what a race with these tech levels pays for an empty hull.
func (r RaceTraits) TrueHullCost(hullID int, have TechRequirements) (Cost, bool) {
	hull := GetHull(hullID)
	if hull == nil {
		return Cost{}, false
	}
	excess := excessLevels(hull.Tech(), have)
	return r.bleedingEdge(r.miniaturized(hull.Cost, excess), hull.Tech(), excess), true
}

// TrueGenesisDeviceCost returns what a race with these tech levels pays for a Genesis Device. The other
// installations of planets always have the same cost.
func (r RaceTraits) TrueGenesisDeviceCost(have TechRequirements) Cost {
	device := GetPlanetaryDefense(DefenseGenesisDevice)
	excess := excessLevels(device.Tech, have)
	return r.bleedingEdge(r.miniaturized(device.Cost, excess), device.Tech, excess)
}

func (t TechRequirements) levels() [6]int {
	return [6]int{t.Energy, t.Weapons, t.Propulsion, t.Construction, t.Electronics, t.Biotech}
}

// excessLevels is by how much the closest of the needed levels is exceeded. Without any, it is the lowest level.
func excessLevels(need, have TechRequirements) int {
	excess := noTechLevelsRequired
	for i, level := range need.levels() {
		if level > 0 {
			excess = min(excess, have.levels()[i]-level)
		}
	}
	if excess == noTechLevelsRequired {
		for _, level := range have.levels() {
			excess = min(excess, level)
		}
	}
	return excess
}

func (r RaceTraits) miniaturized(cost Cost, excess int) Cost {
	if excess < 1 {
		return cost
	}
	excess = min(excess, maxExcessLevels)
	discount := min(excess*discountPerLevel, maxDiscount)
	if r.has(LRTIndexBET) {
		discount = min(excess*discountPerLevelBET, maxDiscountBET)
	}
	return cost.each(func(c int) int {
		if c == 0 {
			return 0
		}
		return max(1, c-(c*discount+50)/100)
	})
}

// bleedingEdge doubles the cost of what the race has just learned to build.
func (r RaceTraits) bleedingEdge(cost Cost, need TechRequirements, excess int) Cost {
	if excess < 1 && r.has(LRTIndexBET) && need != (TechRequirements{}) {
		return cost.Times(2)
	}
	return cost
}

func (c Cost) each(change func(int) int) Cost {
	return Cost{Resources: change(c.Resources), Ironium: change(c.Ironium), Boranium: change(c.Boranium), Germanium: change(c.Germanium)}
}

// Plus adds two costs.
func (c Cost) Plus(other Cost) Cost {
	return Cost{Resources: c.Resources + other.Resources, Ironium: c.Ironium + other.Ironium, Boranium: c.Boranium + other.Boranium, Germanium: c.Germanium + other.Germanium}
}

// Times returns the cost of several of the same.
func (c Cost) Times(count int) Cost {
	return c.each(func(n int) int { return n * count })
}
