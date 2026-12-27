package data

// HullPlace is where a slot is drawn on the schematic of a hull. The unit is half the side of a slot.
type HullPlace struct{ X, Y int }

// HullArea is where the cargo hold or the space dock is drawn, in the same unit. It is empty without any.
type HullArea struct{ X, Y, Width, Height int }

// HullLayout is the schematic of a hull in the ship designer.
type HullLayout struct {
	Slots []HullPlace // in the order of Hull.Slots
	Hold  HullArea
}

// Layout returns the schematic of the hull.
func (h *Hull) Layout() HullLayout { return hullLayouts[h.ID] }

// Armed tells if the hull could have weapons, for the parts that only fit on the others.
func (h *Hull) Armed() bool { return armedHulls[h.ID] }

// armedHulls are those with an imdAttack in the source of Stars!.
var armedHulls = map[int]bool{
	HullScout:         true,
	HullFrigate:       true,
	HullDestroyer:     true,
	HullCruiser:       true,
	HullBattleCruiser: true,
	HullBattleship:    true,
	HullDreadnought:   true,
	HullPrivateer:     true,
	HullRogue:         true,
	HullGalleon:       true,
	HullMiniBomber:    true,
	HullB17Bomber:     true,
	HullStealthBomber: true,
	HullB52Bomber:     true,
	HullNubian:        true,
	HullMiniMorph:     true,
	HullMetaMorph:     true,
	HullOrbitalFort:   true,
	HullSpaceDock:     true,
	HullSpaceStation:  true,
	HullUltraStation:  true,
	HullDeathStar:     true,
}

// hullLayouts are from rgbrc and wrcCargo in the source of Stars!.
var hullLayouts = map[int]HullLayout{
	HullSmallFreighter:  {Slots: []HullPlace{{1, 3}, {7, 3}, {5, 3}}, Hold: HullArea{3, 3, 2, 2}},
	HullMediumFreighter: {Slots: []HullPlace{{0, 3}, {8, 3}, {6, 3}}, Hold: HullArea{2, 3, 4, 2}},
	HullLargeFreighter:  {Slots: []HullPlace{{0, 3}, {6, 2}, {6, 4}}, Hold: HullArea{2, 2, 4, 4}},
	HullSuperFreighter:  {Slots: []HullPlace{{0, 4}, {8, 2}, {8, 4}, {8, 6}}, Hold: HullArea{2, 2, 6, 6}},
	HullScout:           {Slots: []HullPlace{{2, 3}, {6, 3}, {4, 3}}},
	HullFrigate:         {Slots: []HullPlace{{1, 3}, {7, 3}, {5, 3}, {3, 3}}},
	HullDestroyer:       {Slots: []HullPlace{{2, 4}, {5, 1}, {5, 7}, {6, 4}, {4, 4}, {3, 2}, {3, 6}}},
	HullCruiser:         {Slots: []HullPlace{{1, 3}, {3, 2}, {3, 4}, {5, 1}, {5, 5}, {7, 3}, {5, 3}}},
	HullBattleCruiser:   {Slots: []HullPlace{{1, 3}, {3, 2}, {3, 4}, {5, 1}, {5, 5}, {7, 3}, {5, 3}}},
	HullBattleship:      {Slots: []HullPlace{{0, 3}, {8, 3}, {6, 2}, {4, 1}, {4, 5}, {2, 0}, {2, 6}, {6, 4}, {4, 3}, {2, 2}, {2, 4}}},
	HullDreadnought:     {Slots: []HullPlace{{0, 4}, {0, 2}, {0, 6}, {2, 1}, {2, 7}, {2, 3}, {2, 5}, {4, 2}, {4, 6}, {4, 4}, {6, 3}, {6, 5}, {8, 4}}},
	HullPrivateer:       {Slots: []HullPlace{{1, 4}, {7, 3}, {7, 5}, {5, 2}, {5, 6}}, Hold: HullArea{3, 4, 4, 2}},
	HullRogue:           {Slots: []HullPlace{{1, 4}, {6, 4}, {6, 6}, {8, 4}, {4, 1}, {4, 7}, {6, 2}, {2, 1}, {2, 7}}, Hold: HullArea{3, 3, 3, 4}},
	HullGalleon:         {Slots: []HullPlace{{0, 4}, {3, 1}, {3, 7}, {5, 1}, {5, 7}, {6, 3}, {6, 5}, {8, 4}}, Hold: HullArea{2, 3, 4, 4}},
	HullMiniColonyShip:  {Slots: []HullPlace{{2, 3}, {6, 3}}, Hold: HullArea{4, 3, 2, 2}},
	HullColonyShip:      {Slots: []HullPlace{{2, 3}, {6, 3}}, Hold: HullArea{4, 3, 2, 2}},
	HullMiniBomber:      {Slots: []HullPlace{{3, 3}, {5, 3}}},
	HullB17Bomber:       {Slots: []HullPlace{{1, 3}, {3, 3}, {5, 3}, {7, 3}}},
	HullStealthBomber:   {Slots: []HullPlace{{2, 3}, {4, 2}, {4, 4}, {6, 2}, {6, 4}}},
	HullB52Bomber:       {Slots: []HullPlace{{1, 3}, {3, 1}, {3, 5}, {5, 2}, {5, 4}, {7, 3}, {3, 3}}},
	HullMidgetMiner:     {Slots: []HullPlace{{3, 3}, {5, 3}}},
	HullMiniMiner:       {Slots: []HullPlace{{2, 3}, {6, 3}, {4, 2}, {4, 4}}},
	HullMiner:           {Slots: []HullPlace{{1, 3}, {7, 3}, {3, 2}, {5, 2}, {3, 4}, {5, 4}}},
	HullMaxiMiner:       {Slots: []HullPlace{{1, 3}, {7, 3}, {3, 2}, {5, 2}, {3, 4}, {5, 4}}},
	HullUltraMiner:      {Slots: []HullPlace{{1, 3}, {7, 3}, {3, 2}, {5, 2}, {3, 4}, {5, 4}}},
	HullFuelTransport:   {Slots: []HullPlace{{3, 3}, {5, 3}}},
	HullSuperFuelXport:  {Slots: []HullPlace{{2, 3}, {4, 3}, {6, 3}}},
	HullMiniMineLayer:   {Slots: []HullPlace{{2, 3}, {4, 2}, {4, 4}, {6, 3}}},
	HullSuperMineLayer:  {Slots: []HullPlace{{1, 3}, {3, 2}, {3, 4}, {5, 3}, {7, 2}, {7, 4}}},
	HullNubian:          {Slots: []HullPlace{{0, 4}, {0, 2}, {0, 6}, {2, 1}, {2, 7}, {2, 3}, {2, 5}, {4, 2}, {4, 6}, {4, 4}, {6, 3}, {6, 5}, {8, 4}}},
	HullMiniMorph:       {Slots: []HullPlace{{0, 3}, {2, 3}, {6, 2}, {6, 4}, {8, 3}, {2, 1}, {2, 5}}, Hold: HullArea{4, 2, 2, 4}},
	HullMetaMorph:       {Slots: []HullPlace{{0, 3}, {2, 3}, {6, 2}, {6, 4}, {8, 3}, {2, 1}, {2, 5}}, Hold: HullArea{4, 2, 2, 4}},
	HullOrbitalFort:     {Slots: []HullPlace{{4, 4}, {4, 2}, {6, 4}, {4, 6}, {2, 4}}},
	HullSpaceDock:       {Slots: []HullPlace{{2, 2}, {4, 1}, {1, 4}, {7, 4}, {4, 7}, {6, 2}, {6, 6}, {2, 6}}, Hold: HullArea{4, 4, 2, 2}},
	HullSpaceStation:    {Slots: []HullPlace{{2, 4}, {5, 0}, {3, 0}, {8, 5}, {0, 5}, {5, 8}, {4, 6}, {3, 8}, {4, 2}, {0, 3}, {6, 4}, {8, 3}}, Hold: HullArea{4, 4, 2, 2}},
	HullUltraStation:    {Slots: []HullPlace{{4, 2}, {0, 5}, {2, 4}, {8, 5}, {2, 6}, {6, 2}, {6, 4}, {3, 0}, {3, 8}, {8, 3}, {4, 6}, {6, 6}, {0, 3}, {2, 2}, {5, 0}, {5, 8}}, Hold: HullArea{4, 4, 2, 2}},
	HullDeathStar:       {Slots: []HullPlace{{4, 1}, {0, 6}, {1, 4}, {8, 6}, {2, 6}, {6, 2}, {7, 4}, {2, 0}, {2, 8}, {8, 2}, {4, 7}, {6, 6}, {0, 2}, {2, 2}, {6, 0}, {6, 8}}, Hold: HullArea{4, 4, 2, 2}},
}
