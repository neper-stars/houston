package data

// The rules below are those of the function of stars.exe that fills the design
// screen (offset 0x519e of the code segment of the PARTS module). The host does
// not check them when it reads a design from an order file.

// Indexes of the primary racial traits, see AllPRTs.
const (
	prtHE = iota
	prtSS
	prtWM
	prtCA
	prtIS
	prtSD
	prtPP
	prtIT
	prtAR
)

// Mystery Trader items, as bits of the field listing those a player owns.
const (
	MTMultiCargoPod          uint16 = 1 << 0
	MTMultiFunctionPod       uint16 = 1 << 1
	MTLangstonShell          uint16 = 1 << 2
	MTMegaPolyShell          uint16 = 1 << 3
	MTAlienMiner             uint16 = 1 << 4
	MTHushABoom              uint16 = 1 << 5
	MTAntiMatterTorpedo      uint16 = 1 << 6
	MTMultiContainedMunition uint16 = 1 << 7
	MTMiniMorph              uint16 = 1 << 8
	MTEnigmaPulsar           uint16 = 1 << 9
	MTGenesisDevice          uint16 = 1 << 10
	MTJumpGate               uint16 = 1 << 11
)

// RaceTraits is what limits the hulls and parts a player can use, besides the
// tech levels.
type RaceTraits struct {
	PRT     int    // Primary racial trait, see AllPRTs
	LRT     uint16 // Bitmask of the lesser racial traits
	MTItems uint16 // Bitmask of the Mystery Trader items the player owns
}

// rule tells if a race can use a hull or a part.
type rule func(r RaceTraits) bool

func (r RaceTraits) has(lrtIndex int) bool { return r.LRT&(1<<lrtIndex) != 0 }

func only(prts ...int) rule {
	return func(r RaceTraits) bool {
		for _, prt := range prts {
			if r.PRT == prt {
				return true
			}
		}
		return false
	}
}

func not(prt int) rule { return func(r RaceTraits) bool { return r.PRT != prt } }

func with(lrtIndex int) rule { return func(r RaceTraits) bool { return r.has(lrtIndex) } }

func without(lrtIndex int) rule { return func(r RaceTraits) bool { return !r.has(lrtIndex) } }

func trader(item uint16) rule { return func(r RaceTraits) bool { return r.MTItems&item != 0 } }

func both(a, b rule) rule { return func(r RaceTraits) bool { return a(r) && b(r) } }

// hullRules contains the hulls that some races cannot use.
var hullRules = map[int]rule{
	HullSuperFreighter: only(prtIS),
	HullBattleCruiser:  only(prtWM),
	HullDreadnought:    only(prtWM),
	HullRogue:          only(prtSS),
	HullMiniColonyShip: only(prtHE),
	HullStealthBomber:  only(prtSS),
	HullMidgetMiner:    both(with(LRTIndexARM), without(LRTIndexOBRM)),
	HullMiner:          both(with(LRTIndexARM), without(LRTIndexOBRM)),
	HullMaxiMiner:      without(LRTIndexOBRM),
	HullUltraMiner:     both(with(LRTIndexARM), without(LRTIndexOBRM)),
	HullFuelTransport:  only(prtIS),
	HullMiniMineLayer:  only(prtSD),
	HullSuperMineLayer: only(prtSD),
	HullMiniMorph:      trader(MTMiniMorph),
	HullMetaMorph:      only(prtHE),
	HullSpaceDock:      with(LRTIndexISB),
	HullUltraStation:   with(LRTIndexISB),
	HullDeathStar:      only(prtAR),
}

// partRules contains the parts that some races cannot use, by slot category
// and part ID (starting at 1).
var partRules = map[uint16]map[int]rule{
	SlotEngine: {
		EngineSettlersDelight:         only(prtHE),
		EngineFuelMizer:               with(LRTIndexIFE),
		EngineInterspace10:            with(LRTIndexNRSE),
		EngineEnigmaPulsar:            trader(MTEnigmaPulsar),
		EngineRadiatingHydroRamScoop:  without(LRTIndexNRSE),
		EngineSubGalacticFuelScoop:    without(LRTIndexNRSE),
		EngineTransGalacticFuelScoop:  without(LRTIndexNRSE),
		EngineTransGalacticSuperScoop: without(LRTIndexNRSE),
		EngineTransGalacticMizerScoop: without(LRTIndexNRSE),
		EngineGalaxyScoop:             both(with(LRTIndexIFE), without(LRTIndexNRSE)),
	},
	SlotScanner: {
		ScannerPickPocket:  only(prtSS),
		ScannerChameleon:   only(prtSS),
		ScannerFerret:      without(LRTIndexNAS),
		ScannerDolphin:     without(LRTIndexNAS),
		ScannerElephant:    without(LRTIndexNAS),
		ScannerRobberBaron: only(prtSS),
	},
	SlotShield: {
		ShieldCrobySharmor:  only(prtIS),
		ShieldShadow:        only(prtSS),
		ShieldLangstonShell: trader(MTLangstonShell),
	},
	SlotArmor: {
		ArmorFieldedKelarium:    only(prtIS),
		ArmorDepletedNeutronium: only(prtSS),
		ArmorMegaPolyShell:      trader(MTMegaPolyShell),
	},
	SlotBeamWeapon: {
		BeamMiniGun:                only(prtIS),
		BeamGatlingNeutrinoCannon:  only(prtWM),
		BeamBlunderbuss:            only(prtWM),
		BeamMultiContainedMunition: trader(MTMultiContainedMunition),
	},
	SlotTorpedo: {
		TorpedoAntiMatter: trader(MTAntiMatterTorpedo),
	},
	SlotBomb: {
		9:  trader(MTHushABoom), // Hush-a-Boom
		10: only(prtCA),         // Retro Bomb
		11: not(prtIS),          // Smart Bomb
		12: not(prtIS),          // Neutron Bomb
		13: not(prtIS),          // Enriched Neutron Bomb
		14: not(prtIS),          // Peerless Bomb
		15: not(prtIS),          // Annihilator Bomb
	},
	SlotMining: {
		MiningRoboMidget: both(with(LRTIndexARM), without(LRTIndexOBRM)),
		MiningRobo:       without(LRTIndexOBRM),
		MiningRoboMaxi:   without(LRTIndexOBRM),
		MiningRoboSuper:  without(LRTIndexOBRM),
		MiningRoboUltra:  both(with(LRTIndexARM), without(LRTIndexOBRM)),
		MiningAlien:      trader(MTAlienMiner),
		MiningOrbitalAdj: only(prtCA),
	},
	SlotMineLayer: {
		1:  only(prtSD),        // Mine Dispenser 40
		2:  not(prtWM),         // Mine Dispenser 50
		3:  only(prtSD),        // Mine Dispenser 80
		4:  only(prtSD),        // Mine Dispenser 130
		5:  only(prtSD),        // Heavy Dispenser 50
		6:  only(prtSD),        // Heavy Dispenser 110
		7:  only(prtSD),        // Heavy Dispenser 200
		8:  only(prtSD, prtIS), // Speed Trap 20
		9:  only(prtSD),        // Speed Trap 30
		10: only(prtSD),        // Speed Trap 50
	},
	SlotOrbital: {
		1:  not(prtHE),  // Stargate 100/250
		2:  only(prtIT), // Stargate any/300
		3:  not(prtHE),  // Stargate 150/600
		4:  not(prtHE),  // Stargate 300/500
		5:  only(prtIT), // Stargate 100/any
		6:  only(prtIT), // Stargate any/800
		7:  only(prtIT), // Stargate any/any
		8:  only(prtPP), // Mass Driver 5
		9:  only(prtPP), // Mass Driver 6
		11: only(prtPP), // Super Driver 8
		12: only(prtPP), // Super Driver 9
		14: only(prtPP), // Ultra Driver 11
		15: only(prtPP), // Ultra Driver 12
		16: only(prtPP), // Ultra Driver 13
	},
	SlotElectrical: {
		ElecTransportCloaking:   only(prtSS),
		ElecUltraStealthCloak:   only(prtSS),
		ElecMultiFunctionPod:    trader(MTMultiFunctionPod),
		ElecJammer10:            only(prtIS),
		ElecJammer50:            only(prtIS),
		ElecFluxCapacitor:       only(prtHE),
		ElecEnergyDampener:      only(prtSD),
		ElecTachyonDetector:     only(prtIS),
		ElecAntiMatterGenerator: only(prtIT),
	},
	SlotMechanical: {
		MechColonizationModule:        not(prtAR),
		MechOrbitalConstructionModule: only(prtAR),
		MechMultiCargoPod:             trader(MTMultiCargoPod),
		MechJumpGate:                  trader(MTJumpGate),
	},
}

// CanUseHull tells if the race can ever build this hull, whatever its tech.
func (r RaceTraits) CanUseHull(hullID int) bool {
	if GetHull(hullID) == nil {
		return false
	}
	allowed, limited := hullRules[hullID]
	return !limited || allowed(r)
}

// CanUsePart tells if the race can ever build a part, whatever its tech. The
// category is one of the Slot constants and part IDs start at 1.
func (r RaceTraits) CanUsePart(category uint16, id int) bool {
	if _, exists := PartTech(category, id); !exists {
		return false
	}
	allowed, limited := partRules[category][id]
	return !limited || allowed(r)
}

// CanUsePlanetary tells if the race can ever have a planetary scanner or defense, or a Genesis Device, whatever its
// tech. IDs are those of PlanetaryScanners and PlanetaryDefenses.
func (r RaceTraits) CanUsePlanetary(id int) bool {
	if scanner := GetPlanetaryScanner(id); scanner != nil {
		return r.PRT != prtAR && (scanner.PenetratingRange == 0 || !r.has(LRTIndexNAS))
	}
	switch id {
	case DefenseSDI, DefenseMissileBattery:
		return r.PRT != prtAR
	case DefenseLaserBattery, DefensePlanetaryShield, DefenseNeutronShield:
		return r.PRT != prtAR && r.PRT != prtWM
	case DefenseGenesisDevice:
		return r.MTItems&MTGenesisDevice != 0
	}
	return false
}

// CanUseTerraformer tells if the race can ever terraform with this technology, whatever its tech.
func (r RaceTraits) CanUseTerraformer(id int) bool {
	if GetTerraformer(id) == nil {
		return false
	}
	return id > TerraformTotal30 || r.has(LRTIndexTT)
}

// PartTech returns the tech levels needed by a part that fits in the slots of a
// ship or starbase. The category is one of the Slot constants and part IDs
// start at 1. It returns false if there is no such part.
func PartTech(category uint16, id int) (TechRequirements, bool) {
	switch category {
	case SlotEngine:
		if p := GetEngine(id); p != nil {
			return p.Tech, true
		}
	case SlotScanner:
		if p := GetScanner(id); p != nil {
			return p.Tech, true
		}
	case SlotShield:
		if p := GetShield(id); p != nil {
			return p.Tech, true
		}
	case SlotArmor:
		if p := GetArmor(id); p != nil {
			return p.Tech, true
		}
	case SlotBeamWeapon:
		if p := GetBeamWeapon(id); p != nil {
			return p.Tech, true
		}
	case SlotTorpedo:
		if p := GetTorpedo(id); p != nil {
			return p.Tech, true
		}
	case SlotBomb:
		if p := GetBomb(id); p != nil {
			return p.Tech, true
		}
	case SlotMining:
		if p := GetMiningRobot(id); p != nil {
			return p.Tech, true
		}
	case SlotMineLayer:
		if p := GetMineLayer(id); p != nil {
			return p.Tech, true
		}
	case SlotOrbital:
		if p := GetOrbital(id); p != nil {
			return p.Tech, true
		}
	case SlotElectrical:
		if p := GetElectrical(id); p != nil {
			return p.Tech, true
		}
	case SlotMechanical:
		if p := GetMechanical(id); p != nil {
			return p.Tech, true
		}
	}
	return TechRequirements{}, false
}
