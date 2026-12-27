// Package data contains static game data and constants for Stars! file parsing.
package data

// Hull ID constants for ship hulls.
// These values correspond to the HullId field in DesignBlock.
const (
	HullSmallFreighter  = 0
	HullMediumFreighter = 1
	HullLargeFreighter  = 2
	HullSuperFreighter  = 3
	HullScout           = 4
	HullFrigate         = 5
	HullDestroyer       = 6
	HullCruiser         = 7
	HullBattleCruiser   = 8
	HullBattleship      = 9
	HullDreadnought     = 10
	HullPrivateer       = 11
	HullRogue           = 12
	HullGalleon         = 13
	HullMiniColonyShip  = 14
	HullColonyShip      = 15
	HullMiniBomber      = 16
	HullB17Bomber       = 17
	HullStealthBomber   = 18
	HullB52Bomber       = 19
	HullMidgetMiner     = 20
	HullMiniMiner       = 21
	HullMiner           = 22
	HullMaxiMiner       = 23
	HullUltraMiner      = 24
	HullFuelTransport   = 25
	HullSuperFuelXport  = 26
	HullMiniMineLayer   = 27
	HullSuperMineLayer  = 28
	HullNubian          = 29
	HullMiniMorph       = 30
	HullMetaMorph       = 31
	// Starbase hulls
	HullOrbitalFort  = 32
	HullSpaceDock    = 33
	HullSpaceStation = 34
	HullUltraStation = 35
	HullDeathStar    = 36
)

// HullNames maps hull IDs to their display names.
var HullNames = map[int]string{
	HullSmallFreighter:  "Small Freighter",
	HullMediumFreighter: "Medium Freighter",
	HullLargeFreighter:  "Large Freighter",
	HullSuperFreighter:  "Super Freighter",
	HullScout:           "Scout",
	HullFrigate:         "Frigate",
	HullDestroyer:       "Destroyer",
	HullCruiser:         "Cruiser",
	HullBattleCruiser:   "Battle Cruiser",
	HullBattleship:      "Battleship",
	HullDreadnought:     "Dreadnought",
	HullPrivateer:       "Privateer",
	HullRogue:           "Rogue",
	HullGalleon:         "Galleon",
	HullMiniColonyShip:  "Mini-Colony Ship",
	HullColonyShip:      "Colony Ship",
	HullMiniBomber:      "Mini Bomber",
	HullB17Bomber:       "B-17 Bomber",
	HullStealthBomber:   "Stealth Bomber",
	HullB52Bomber:       "B-52 Bomber",
	HullMidgetMiner:     "Midget Miner",
	HullMiniMiner:       "Mini-Miner",
	HullMiner:           "Miner",
	HullMaxiMiner:       "Maxi-Miner",
	HullUltraMiner:      "Ultra-Miner",
	HullFuelTransport:   "Fuel Transport",
	HullSuperFuelXport:  "Super-Fuel Xport",
	HullMiniMineLayer:   "Mini Mine Layer",
	HullSuperMineLayer:  "Super Mine Layer",
	HullNubian:          "Nubian",
	HullMiniMorph:       "Mini Morph",
	HullMetaMorph:       "Meta Morph",
	HullOrbitalFort:     "Orbital Fort",
	HullSpaceDock:       "Space Dock",
	HullSpaceStation:    "Space Station",
	HullUltraStation:    "Ultra Station",
	HullDeathStar:       "Death Star",
}

// HullNameToID maps hull names to their IDs.
// Names are stored with their canonical spelling from the game.
var HullNameToID = map[string]int{
	"Small Freighter":  HullSmallFreighter,
	"Medium Freighter": HullMediumFreighter,
	"Large Freighter":  HullLargeFreighter,
	"Super Freighter":  HullSuperFreighter,
	"Scout":            HullScout,
	"Frigate":          HullFrigate,
	"Destroyer":        HullDestroyer,
	"Cruiser":          HullCruiser,
	"Battle Cruiser":   HullBattleCruiser,
	"Battleship":       HullBattleship,
	"Dreadnought":      HullDreadnought,
	"Privateer":        HullPrivateer,
	"Rogue":            HullRogue,
	"Galleon":          HullGalleon,
	"Mini-Colony Ship": HullMiniColonyShip,
	"Colony Ship":      HullColonyShip,
	"Mini Bomber":      HullMiniBomber,
	"B-17 Bomber":      HullB17Bomber,
	"Stealth Bomber":   HullStealthBomber,
	"B-52 Bomber":      HullB52Bomber,
	"Midget Miner":     HullMidgetMiner,
	"Mini-Miner":       HullMiniMiner,
	"Miner":            HullMiner,
	"Maxi-Miner":       HullMaxiMiner,
	"Ultra-Miner":      HullUltraMiner,
	"Fuel Transport":   HullFuelTransport,
	"Super-Fuel Xport": HullSuperFuelXport,
	"Mini Mine Layer":  HullMiniMineLayer,
	"Super Mine Layer": HullSuperMineLayer,
	"Nubian":           HullNubian,
	"Mini Morph":       HullMiniMorph,
	"Meta Morph":       HullMetaMorph,
	"Orbital Fort":     HullOrbitalFort,
	"Space Dock":       HullSpaceDock,
	"Space Station":    HullSpaceStation,
	"Ultra Station":    HullUltraStation,
	"Death Star":       HullDeathStar,
}

// IsStarbaseHull returns true if the hull ID is a starbase hull.
func IsStarbaseHull(hullID int) bool {
	return hullID >= HullOrbitalFort
}

// Slot category bitmasks (what item types a slot accepts)
// These can be combined (OR'd) for multi-type slots
const (
	SlotEngine     uint16 = 0x0001
	SlotScanner    uint16 = 0x0002
	SlotShield     uint16 = 0x0004
	SlotArmor      uint16 = 0x0008
	SlotBeamWeapon uint16 = 0x0010
	SlotTorpedo    uint16 = 0x0020
	SlotBomb       uint16 = 0x0040
	SlotMining     uint16 = 0x0080
	SlotMineLayer  uint16 = 0x0100
	SlotOrbital    uint16 = 0x0200
	SlotPlanetary  uint16 = 0x0400
	SlotElectrical uint16 = 0x0800
	SlotMechanical uint16 = 0x1000

	// Common slot combinations
	SlotWeapon          = SlotBeamWeapon | SlotTorpedo                  // 0x0030
	SlotShieldArmor     = SlotShield | SlotArmor                        // 0x000C
	SlotElecMech        = SlotElectrical | SlotMechanical               // 0x1800
	SlotScannerElecMech = SlotScanner | SlotElectrical | SlotMechanical // 0x1802
	SlotShieldElecMech  = SlotShield | SlotElectrical | SlotMechanical  // 0x1804
	SlotMineElecMech    = SlotMineLayer | SlotElecMech                  // 0x1900
	SlotOrbitalElec     = SlotOrbital | SlotElectrical                  // 0x0A00

	// SlotArmorScannerElecMech is only used by the mining hulls (0x180A)
	SlotArmorScannerElecMech = SlotArmor | SlotScannerElecMech

	// GeneralPurpose accepts most item types (0x193E)
	SlotGeneralPurpose = SlotScanner | SlotShield | SlotArmor | SlotBeamWeapon |
		SlotTorpedo | SlotMineLayer | SlotElectrical | SlotMechanical
)

// HullSlot defines a slot on a hull
type HullSlot struct {
	Category uint16 // Bitmask of accepted item types
	MaxItems int    // Maximum number of items in this slot
}

// Hull defines a ship or starbase hull type
type Hull struct {
	ID            int
	Name          string
	Mass          int
	Armor         int
	FuelCapacity  int
	CargoCapacity int
	Initiative    int  // Of the hull alone, the parts add theirs
	Cost          Cost // Without what it holds, see RaceTraits.TrueHullCost
	IsStarbase    bool
	Slots         []HullSlot
}

// hullConstruction is the construction level needed by each hull. Hulls missing
// here need none. No hull needs another field.
var hullConstruction = map[int]int{
	HullMediumFreighter: 3,
	HullLargeFreighter:  8,
	HullSuperFreighter:  13,
	HullFrigate:         6,
	HullDestroyer:       3,
	HullCruiser:         9,
	HullBattleCruiser:   10,
	HullBattleship:      13,
	HullDreadnought:     16,
	HullPrivateer:       4,
	HullRogue:           8,
	HullGalleon:         11,
	HullMiniBomber:      1,
	HullB17Bomber:       6,
	HullStealthBomber:   8,
	HullB52Bomber:       15,
	HullMiniMiner:       2,
	HullMiner:           6,
	HullMaxiMiner:       11,
	HullUltraMiner:      14,
	HullFuelTransport:   4,
	HullSuperFuelXport:  7,
	HullSuperMineLayer:  15,
	HullNubian:          26,
	HullMiniMorph:       8,
	HullMetaMorph:       10,
	HullSpaceDock:       4,
	HullUltraStation:    12,
	HullDeathStar:       17,
}

// Tech returns the tech levels needed to build this hull.
func (h *Hull) Tech() TechRequirements {
	return TechRequirements{Construction: hullConstruction[h.ID]}
}

// Accepts returns true if this slot accepts the given item category
func (s HullSlot) Accepts(itemCategory uint16) bool {
	return (s.Category & itemCategory) != 0
}

// Hulls contains all hull definitions indexed by hull ID.
// The values and the order of the slots are those of the table in stars.exe: the
// slots of a design in the files follow the same order.
var Hulls = map[int]*Hull{
	HullSmallFreighter: {
		ID: HullSmallFreighter, Name: "Small Freighter",
		Cost: Cost{20, 12, 0, 17},
		Mass: 25, Armor: 25, FuelCapacity: 130, CargoCapacity: 70,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotScannerElecMech, 1},
			{SlotShieldArmor, 1},
		},
	},
	HullMediumFreighter: {
		ID: HullMediumFreighter, Name: "Medium Freighter",
		Cost: Cost{40, 20, 0, 19},
		Mass: 60, Armor: 50, FuelCapacity: 450, CargoCapacity: 210,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotScannerElecMech, 1},
			{SlotShieldArmor, 1},
		},
	},
	HullLargeFreighter: {
		ID: HullLargeFreighter, Name: "Large Freighter",
		Cost: Cost{100, 35, 0, 21},
		Mass: 125, Armor: 150, FuelCapacity: 2600, CargoCapacity: 1200,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotScannerElecMech, 2},
			{SlotShieldArmor, 2},
		},
	},
	HullSuperFreighter: {
		ID: HullSuperFreighter, Name: "Super Freighter",
		Cost: Cost{125, 45, 0, 21},
		Mass: 175, Armor: 400, FuelCapacity: 8000, CargoCapacity: 3000,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotScannerElecMech, 3},
			{SlotShieldArmor, 5},
			{SlotElectrical, 2},
		},
	},
	HullScout: {
		ID: HullScout, Name: "Scout",
		Cost: Cost{10, 4, 2, 4},
		Mass: 8, Armor: 20, FuelCapacity: 50, CargoCapacity: 0, Initiative: 1,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotScanner, 1},
			{SlotGeneralPurpose, 1},
		},
	},
	HullFrigate: {
		ID: HullFrigate, Name: "Frigate",
		Cost: Cost{12, 4, 2, 4},
		Mass: 8, Armor: 45, FuelCapacity: 125, CargoCapacity: 0, Initiative: 4,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotScanner, 2},
			{SlotGeneralPurpose, 3},
			{SlotShieldArmor, 2},
		},
	},
	HullDestroyer: {
		ID: HullDestroyer, Name: "Destroyer",
		Cost: Cost{35, 15, 3, 5},
		Mass: 30, Armor: 200, FuelCapacity: 280, CargoCapacity: 0, Initiative: 3,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotWeapon, 1},
			{SlotWeapon, 1},
			{SlotGeneralPurpose, 1},
			{SlotArmor, 2},
			{SlotMechanical, 1},
			{SlotElectrical, 1},
		},
	},
	HullCruiser: {
		ID: HullCruiser, Name: "Cruiser",
		Cost: Cost{85, 40, 5, 8},
		Mass: 90, Armor: 700, FuelCapacity: 600, CargoCapacity: 0, Initiative: 5,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotShieldElecMech, 1},
			{SlotShieldElecMech, 1},
			{SlotWeapon, 2},
			{SlotWeapon, 2},
			{SlotGeneralPurpose, 2},
			{SlotShieldArmor, 2},
		},
	},
	HullBattleCruiser: {
		ID: HullBattleCruiser, Name: "Battle Cruiser",
		Cost: Cost{120, 55, 8, 12},
		Mass: 120, Armor: 1000, FuelCapacity: 1400, CargoCapacity: 0, Initiative: 5,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotShieldElecMech, 2},
			{SlotShieldElecMech, 2},
			{SlotWeapon, 3},
			{SlotWeapon, 3},
			{SlotGeneralPurpose, 3},
			{SlotShieldArmor, 4},
		},
	},
	HullBattleship: {
		ID: HullBattleship, Name: "Battleship",
		Cost: Cost{225, 120, 25, 20},
		Mass: 222, Armor: 2000, FuelCapacity: 2800, CargoCapacity: 0, Initiative: 10,
		Slots: []HullSlot{
			{SlotEngine, 4},
			{SlotScannerElecMech, 1},
			{SlotShield, 8},
			{SlotWeapon, 6},
			{SlotWeapon, 6},
			{SlotWeapon, 2},
			{SlotWeapon, 2},
			{SlotWeapon, 4},
			{SlotArmor, 6},
			{SlotElectrical, 3},
			{SlotElectrical, 3},
		},
	},
	HullDreadnought: {
		ID: HullDreadnought, Name: "Dreadnought",
		Cost: Cost{275, 140, 30, 25},
		Mass: 250, Armor: 4500, FuelCapacity: 4500, CargoCapacity: 0, Initiative: 10,
		Slots: []HullSlot{
			{SlotEngine, 5},
			{SlotShieldArmor, 4},
			{SlotShieldArmor, 4},
			{SlotWeapon, 6},
			{SlotWeapon, 6},
			{SlotElectrical, 4},
			{SlotElectrical, 4},
			{SlotWeapon, 8},
			{SlotWeapon, 8},
			{SlotArmor, 8},
			{SlotWeapon | SlotShield, 5},
			{SlotWeapon | SlotShield, 5},
			{SlotGeneralPurpose, 2},
		},
	},
	HullPrivateer: {
		ID: HullPrivateer, Name: "Privateer",
		Cost: Cost{50, 50, 3, 2},
		Mass: 65, Armor: 150, FuelCapacity: 650, CargoCapacity: 250, Initiative: 3,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotShieldArmor, 2},
			{SlotScannerElecMech, 1},
			{SlotGeneralPurpose, 1},
			{SlotGeneralPurpose, 1},
		},
	},
	HullRogue: {
		ID: HullRogue, Name: "Rogue",
		Cost: Cost{60, 80, 5, 5},
		Mass: 75, Armor: 450, FuelCapacity: 2250, CargoCapacity: 500, Initiative: 4,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotShieldArmor, 3},
			{SlotMineElecMech, 2},
			{SlotScanner, 1},
			{SlotGeneralPurpose, 2},
			{SlotGeneralPurpose, 2},
			{SlotMineElecMech, 2},
			{SlotElectrical, 1},
			{SlotElectrical, 1},
		},
	},
	HullGalleon: {
		ID: HullGalleon, Name: "Galleon",
		Cost: Cost{105, 70, 5, 5},
		Mass: 125, Armor: 900, FuelCapacity: 2500, CargoCapacity: 1000, Initiative: 4,
		Slots: []HullSlot{
			{SlotEngine, 4},
			{SlotShieldArmor, 2},
			{SlotShieldArmor, 2},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotMineElecMech, 2},
			{SlotElecMech, 2},
			{SlotScanner, 2},
		},
	},
	HullMiniColonyShip: {
		ID: HullMiniColonyShip, Name: "Mini-Colony Ship",
		Cost: Cost{3, 2, 0, 2},
		Mass: 8, Armor: 10, FuelCapacity: 150, CargoCapacity: 10,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotMechanical, 1},
		},
	},
	HullColonyShip: {
		ID: HullColonyShip, Name: "Colony Ship",
		Cost: Cost{20, 10, 0, 15},
		Mass: 20, Armor: 20, FuelCapacity: 200, CargoCapacity: 25,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotMechanical, 1},
		},
	},
	HullMiniBomber: {
		ID: HullMiniBomber, Name: "Mini Bomber",
		Cost: Cost{35, 20, 5, 10},
		Mass: 28, Armor: 50, FuelCapacity: 120, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotBomb, 2},
		},
	},
	HullB17Bomber: {
		ID: HullB17Bomber, Name: "B-17 Bomber",
		Cost: Cost{150, 55, 10, 10},
		Mass: 69, Armor: 175, FuelCapacity: 400, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotBomb, 4},
			{SlotBomb, 4},
			{SlotScannerElecMech, 1},
		},
	},
	HullStealthBomber: {
		ID: HullStealthBomber, Name: "Stealth Bomber",
		Cost: Cost{175, 55, 10, 15},
		Mass: 70, Armor: 225, FuelCapacity: 750, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotBomb, 4},
			{SlotBomb, 4},
			{SlotScannerElecMech, 1},
			{SlotElectrical, 3},
		},
	},
	HullB52Bomber: {
		ID: HullB52Bomber, Name: "B-52 Bomber",
		Cost: Cost{280, 90, 15, 10},
		Mass: 110, Armor: 450, FuelCapacity: 750, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotBomb, 4},
			{SlotBomb, 4},
			{SlotBomb, 4},
			{SlotBomb, 4},
			{SlotScannerElecMech, 2},
			{SlotShield, 2},
		},
	},
	HullMidgetMiner: {
		ID: HullMidgetMiner, Name: "Midget Miner",
		Cost: Cost{20, 10, 0, 3},
		Mass: 10, Armor: 100, FuelCapacity: 210, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotMining, 2},
		},
	},
	HullMiniMiner: {
		ID: HullMiniMiner, Name: "Mini-Miner",
		Cost: Cost{50, 25, 0, 6},
		Mass: 80, Armor: 130, FuelCapacity: 210, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotScannerElecMech, 1},
			{SlotMining, 1},
			{SlotMining, 1},
		},
	},
	HullMiner: {
		ID: HullMiner, Name: "Miner",
		Cost: Cost{110, 32, 0, 6},
		Mass: 110, Armor: 475, FuelCapacity: 500, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotArmorScannerElecMech, 2},
			{SlotMining, 2},
			{SlotMining, 1},
			{SlotMining, 2},
			{SlotMining, 1},
		},
	},
	HullMaxiMiner: {
		ID: HullMaxiMiner, Name: "Maxi-Miner",
		Cost: Cost{140, 32, 0, 6},
		Mass: 110, Armor: 1400, FuelCapacity: 850, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotArmorScannerElecMech, 2},
			{SlotMining, 4},
			{SlotMining, 1},
			{SlotMining, 4},
			{SlotMining, 1},
		},
	},
	HullUltraMiner: {
		ID: HullUltraMiner, Name: "Ultra-Miner",
		Cost: Cost{130, 30, 0, 6},
		Mass: 100, Armor: 1500, FuelCapacity: 1300, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotArmorScannerElecMech, 3},
			{SlotMining, 4},
			{SlotMining, 2},
			{SlotMining, 4},
			{SlotMining, 2},
		},
	},
	HullFuelTransport: {
		ID: HullFuelTransport, Name: "Fuel Transport",
		Cost: Cost{50, 10, 0, 5},
		Mass: 12, Armor: 5, FuelCapacity: 750, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotShield, 1},
		},
	},
	HullSuperFuelXport: {
		ID: HullSuperFuelXport, Name: "Super-Fuel Xport",
		Cost: Cost{70, 20, 0, 8},
		Mass: 111, Armor: 12, FuelCapacity: 2250, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotShield, 2},
			{SlotScanner, 1},
		},
	},
	HullMiniMineLayer: {
		ID: HullMiniMineLayer, Name: "Mini Mine Layer",
		Cost: Cost{20, 8, 2, 5},
		Mass: 10, Armor: 60, FuelCapacity: 400, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 1},
			{SlotMineLayer, 2},
			{SlotMineLayer, 2},
			{SlotScannerElecMech, 1},
		},
	},
	HullSuperMineLayer: {
		ID: HullSuperMineLayer, Name: "Super Mine Layer",
		Cost: Cost{30, 20, 3, 9},
		Mass: 30, Armor: 1200, FuelCapacity: 2200, CargoCapacity: 0,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotMineLayer, 8},
			{SlotMineLayer, 8},
			{SlotShieldArmor, 3},
			{SlotScannerElecMech, 3},
			{SlotMineElecMech, 3},
		},
	},
	HullNubian: {
		ID: HullNubian, Name: "Nubian",
		Cost: Cost{150, 75, 12, 12},
		Mass: 100, Armor: 5000, FuelCapacity: 5000, CargoCapacity: 0, Initiative: 2,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 3},
		},
	},
	HullMiniMorph: {
		ID: HullMiniMorph, Name: "Mini Morph",
		Cost: Cost{100, 30, 8, 8},
		Mass: 70, Armor: 250, FuelCapacity: 400, CargoCapacity: 150, Initiative: 2,
		Slots: []HullSlot{
			{SlotEngine, 2},
			{SlotGeneralPurpose, 3},
			{SlotGeneralPurpose, 1},
			{SlotGeneralPurpose, 1},
			{SlotGeneralPurpose, 1},
			{SlotGeneralPurpose, 2},
			{SlotGeneralPurpose, 2},
		},
	},
	HullMetaMorph: {
		ID: HullMetaMorph, Name: "Meta Morph",
		Cost: Cost{120, 50, 12, 12},
		Mass: 85, Armor: 500, FuelCapacity: 700, CargoCapacity: 300, Initiative: 2,
		Slots: []HullSlot{
			{SlotEngine, 3},
			{SlotGeneralPurpose, 8},
			{SlotGeneralPurpose, 2},
			{SlotGeneralPurpose, 2},
			{SlotGeneralPurpose, 1},
			{SlotGeneralPurpose, 2},
			{SlotGeneralPurpose, 2},
		},
	},

	// Starbases
	HullOrbitalFort: {
		ID: HullOrbitalFort, Name: "Orbital Fort",
		Cost: Cost{80, 24, 0, 34},
		Mass: 0, Armor: 100, FuelCapacity: 0, CargoCapacity: 0, Initiative: 10,
		IsStarbase: true,
		Slots: []HullSlot{
			{SlotOrbitalElec, 1},
			{SlotWeapon, 12},
			{SlotShieldArmor, 12},
			{SlotWeapon, 12},
			{SlotShieldArmor, 12},
		},
	},
	HullSpaceDock: {
		ID: HullSpaceDock, Name: "Space Dock",
		Cost: Cost{200, 40, 10, 50},
		Mass: 0, Armor: 250, FuelCapacity: 0, CargoCapacity: 200, Initiative: 12,
		IsStarbase: true,
		Slots: []HullSlot{
			{SlotOrbitalElec, 1},
			{SlotWeapon, 16},
			{SlotShieldArmor, 24},
			{SlotWeapon, 16},
			{SlotShield, 24},
			{SlotElectrical, 2},
			{SlotElectrical, 2},
			{SlotWeapon, 16},
		},
	},
	HullSpaceStation: {
		ID: HullSpaceStation, Name: "Space Station",
		Cost: Cost{1200, 240, 160, 500},
		Mass: 0, Armor: 500, FuelCapacity: 0, CargoCapacity: 65535, Initiative: 14,
		IsStarbase: true,
		Slots: []HullSlot{
			{SlotOrbitalElec, 1},
			{SlotWeapon, 16},
			{SlotShield, 16},
			{SlotWeapon, 16},
			{SlotShieldArmor, 16},
			{SlotShield, 16},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
			{SlotOrbitalElec, 1},
			{SlotShieldArmor, 16},
		},
	},
	HullUltraStation: {
		ID: HullUltraStation, Name: "Ultra Station",
		Cost: Cost{1200, 240, 160, 600},
		Mass: 0, Armor: 1000, FuelCapacity: 0, CargoCapacity: 65535, Initiative: 16,
		IsStarbase: true,
		Slots: []HullSlot{
			{SlotOrbitalElec, 1},
			{SlotWeapon, 16},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
			{SlotShield, 20},
			{SlotShield, 20},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
			{SlotOrbitalElec, 1},
			{SlotShieldArmor, 20},
			{SlotWeapon, 16},
			{SlotShieldArmor, 20},
			{SlotElectrical, 3},
			{SlotWeapon, 16},
		},
	},
	HullDeathStar: {
		ID: HullDeathStar, Name: "Death Star",
		Cost: Cost{1500, 240, 160, 700},
		Mass: 0, Armor: 1500, FuelCapacity: 0, CargoCapacity: 65535, Initiative: 18,
		IsStarbase: true,
		Slots: []HullSlot{
			{SlotOrbitalElec, 1},
			{SlotWeapon, 32},
			{SlotElectrical, 4},
			{SlotElectrical, 4},
			{SlotShield, 30},
			{SlotShield, 30},
			{SlotElectrical, 4},
			{SlotWeapon, 32},
			{SlotElectrical, 4},
			{SlotWeapon, 32},
			{SlotOrbitalElec, 1},
			{SlotShieldArmor, 20},
			{SlotElectrical, 4},
			{SlotShieldArmor, 20},
			{SlotElectrical, 4},
			{SlotWeapon, 32},
		},
	},
}

// GetHull returns the hull definition for the given hull ID, or nil if not found
func GetHull(hullID int) *Hull {
	return Hulls[hullID]
}
