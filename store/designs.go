package store

import (
	"math"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

// DesignEntity represents a ship or starbase design.
type DesignEntity struct {
	meta EntityMeta

	// Identification
	DesignNumber int  // Slot 0-15
	Owner        int  // Player index
	IsStarbase   bool // True if starbase design

	// Design info
	Name   string
	HullId int // Hull type ID (see data.Hull* constants)

	// Raw block (preserved for re-encoding)
	designBlock *blocks.DesignBlock
}

// Meta returns the entity metadata.
func (d *DesignEntity) Meta() *EntityMeta {
	return &d.meta
}

// RawBlocks returns the original blocks.
func (d *DesignEntity) RawBlocks() []blocks.Block {
	if d.designBlock != nil {
		return []blocks.Block{*d.designBlock}
	}
	return nil
}

// SetDirty marks the entity as modified.
func (d *DesignEntity) SetDirty() {
	d.meta.Dirty = true
}

// newDesignEntityFromBlock creates a DesignEntity from a DesignBlock.
func newDesignEntityFromBlock(db *blocks.DesignBlock, owner int, source *FileSource) *DesignEntity {
	entityType := EntityTypeDesign
	if db.IsStarbase {
		entityType = EntityTypeStarbaseDesign
	}

	// Full designs (with component info) have higher quality than partial designs
	quality := QualityFull
	if !db.IsFullDesign {
		quality = QualityPartial
	}

	entity := &DesignEntity{
		meta: EntityMeta{
			Key: EntityKey{
				Type:   entityType,
				Owner:  owner,
				Number: db.DesignNumber,
			},
			BestSource: source,
			Quality:    quality,
			Turn:       source.Turn,
		},
		DesignNumber: db.DesignNumber,
		Owner:        owner,
		IsStarbase:   db.IsStarbase,
		Name:         db.Name,
		HullId:       db.HullId,
		designBlock:  db,
	}
	entity.meta.AddSource(source)
	return entity
}

// hiddenScanners are the ranges of the items that scan without being scanners.
var hiddenScanners = map[uint16]map[int]data.ScannerStats{
	blocks.ItemCategoryArmor:      {data.ArmorMegaPolyShell: {NormalRange: 80, PenetratingRange: 40}},
	blocks.ItemCategoryBeamWeapon: {data.BeamMultiContainedMunition: {NormalRange: 150, PenetratingRange: 75}},
	blocks.ItemCategoryShield:     {data.ShieldLangstonShell: {NormalRange: 50, PenetratingRange: 25}},
}

// GetScannerRanges returns the normal and penetrating ranges of all the scanners equipped on this design,
// and of the items that scan without being scanners. It does not know the race: see ScannerRangesFor.
//
// Returns (0, 0) if no scanners are equipped.
func (d *DesignEntity) GetScannerRanges() (normal, penetrating int) {
	return d.scannerRanges(data.ScannerStats{})
}

// ScannerRangesFor returns the ranges of a ship of this design for its owner: with the scanner that some
// races have in some hulls, and the longer range of those with No Advanced Scanners. This is
// GetShdefScannerRange in the source of Stars!.
func (d *DesignEntity) ScannerRangesFor(player *PlayerEntity) (normal, penetrating int) {
	builtIn := data.ScannerStats{}
	if prt := data.GetPRT(player.PRT); prt != nil && prt.HasFleetIntrinsicScannerForHull(d.HullId) {
		builtIn = prt.FleetIntrinsicScannerRange(player.Tech.Electronics)
	}
	normal, penetrating = d.scannerRanges(builtIn)
	if nas := data.GetLRTByCode("NAS"); nas != nil && player.HasLRT(nas.Bitmask) {
		normal *= nas.NormalScannerMultiplier // what penetrates stays
	}
	return normal, penetrating
}

// scannerRanges combines scanners: the range is the 4th root of the sum of the 4th powers.
func (d *DesignEntity) scannerRanges(builtIn data.ScannerStats) (normal, penetrating int) {
	normal4, penetrating4 := 0.0, 0.0
	add := func(s data.ScannerStats, count int) {
		normal4 += math.Pow(float64(s.NormalRange), 4) * float64(count)
		penetrating4 += math.Pow(float64(s.PenetratingRange), 4) * float64(count)
	}
	add(builtIn, 1)
	if d.designBlock != nil {
		for _, slot := range d.designBlock.Slots {
			// ItemId is 0-indexed, the constants of the items are 1-indexed
			if slot.Category == blocks.ItemCategoryScanner {
				if s, ok := data.GetShipScannerStats(slot.ItemId + 1); ok {
					add(s, slot.Count)
				}
			} else if s, ok := hiddenScanners[slot.Category][slot.ItemId+1]; ok {
				add(s, slot.Count)
			}
		}
	}
	return int(math.Sqrt(math.Sqrt(normal4))), int(math.Sqrt(math.Sqrt(penetrating4)))
}

// GetNormalScannerRange returns the normal range of GetScannerRanges.
func (d *DesignEntity) GetNormalScannerRange() int {
	normal, _ := d.GetScannerRanges()
	return normal
}

// GetPenetratingScannerRange returns the penetrating range of GetScannerRanges.
func (d *DesignEntity) GetPenetratingScannerRange() int {
	_, pen := d.GetScannerRanges()
	return pen
}

// HasScanner returns true if this design has any scanner equipped.
func (d *DesignEntity) HasScanner() bool {
	normal, pen := d.GetScannerRanges()
	return normal > 0 || pen > 0
}

// Hull returns the hull definition for this design.
// Returns nil if the hull ID is unknown.
func (d *DesignEntity) Hull() *data.Hull {
	return data.Hulls[d.HullId]
}

// EquippedItem represents an item equipped in a design slot.
type EquippedItem struct {
	SlotIndex int    // Index in the design's slot array
	Category  uint16 // Item category (blocks.ItemCategory*)
	ItemID    int    // 1-indexed item ID (for data lookup)
	Count     int    // Number of items in this slot
}

// EquippedItems returns all non-empty slots in this design.
func (d *DesignEntity) EquippedItems() []EquippedItem {
	if d.designBlock == nil {
		return nil
	}

	var items []EquippedItem
	for i, slot := range d.designBlock.Slots {
		if slot.Count == 0 {
			continue
		}
		items = append(items, EquippedItem{
			SlotIndex: i,
			Category:  slot.Category,
			ItemID:    slot.ItemId + 1, // Convert to 1-indexed
			Count:     slot.Count,
		})
	}
	return items
}

// ItemsByCategory returns all equipped items of a specific category.
func (d *DesignEntity) ItemsByCategory(category uint16) []EquippedItem {
	if d.designBlock == nil {
		return nil
	}

	var items []EquippedItem
	for i, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != category {
			continue
		}
		items = append(items, EquippedItem{
			SlotIndex: i,
			Category:  slot.Category,
			ItemID:    slot.ItemId + 1,
			Count:     slot.Count,
		})
	}
	return items
}

// Cost returns what its owner pays for the design. It needs their technology: only the player of the file has it.
// From UpdateShdefCost of the original.
func (d *DesignEntity) Cost(owner *PlayerEntity) data.Cost {
	race := owner.Traits()
	cost, _ := race.TrueHullCost(d.HullId, owner.Tech)
	for _, item := range d.EquippedItems() {
		part, _ := race.TruePartCost(item.Category, item.ItemID, owner.Tech)
		cost = cost.Plus(part.Times(item.Count))
	}
	return cost
}

// Mass returns the mass of a ship of this design, without cargo: its hull and its parts.
func (d *DesignEntity) Mass() int {
	if d.designBlock == nil {
		return 0
	}
	if len(d.designBlock.Slots) == 0 && d.designBlock.Mass > 0 {
		return d.designBlock.Mass // of others: the file has the mass instead of the parts
	}
	total := 0
	if hull := d.Hull(); hull != nil {
		total = hull.Mass
	}
	for _, item := range d.EquippedItems() {
		total += partMass(item.Category, item.ItemID) * item.Count
	}
	return total
}

func partMass(category uint16, id int) int {
	switch category {
	case blocks.ItemCategoryEngine:
		if p := data.GetEngine(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryScanner:
		if p := data.GetScanner(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryShield:
		if p := data.GetShield(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryArmor:
		if p := data.GetArmor(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryBeamWeapon:
		if p := data.GetBeamWeapon(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryTorpedo:
		if p := data.GetTorpedo(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryBomb:
		if p := data.GetBomb(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryMiningRobot:
		if p := data.GetMiningRobot(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryMineLayer:
		if p := data.GetMineLayer(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryOrbital:
		if p := data.GetOrbital(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryElectrical:
		if p := data.GetElectrical(id); p != nil {
			return p.Mass
		}
	case blocks.ItemCategoryMechanical:
		if p := data.GetMechanical(id); p != nil {
			return p.Mass
		}
	}
	return 0
}

// GetCloakPercent returns the cloak units of a ship of this design, not a percentage: see FleetEntity.CloakPercent.
func (d *DesignEntity) GetCloakPercent() int {
	total := 0
	for _, item := range d.EquippedItems() {
		total += cloakUnits(item.Category, item.ItemID) * item.Count
	}
	return total
}

// cloakUnits follows CPtsCloakFromLphs in the source of Stars!. The parts of the Mystery Trader have some too.
func cloakUnits(category uint16, id int) int {
	switch category {
	case blocks.ItemCategoryElectrical:
		if p := data.GetElectrical(id); p != nil {
			return p.CloakPercent
		}
	case blocks.ItemCategoryScanner:
		if p := data.GetScanner(id); p != nil {
			return p.CloakPercent
		}
	case blocks.ItemCategoryArmor:
		if id == data.ArmorMegaPolyShell {
			return 40
		}
		if p := data.GetArmor(id); p != nil {
			return p.CloakPercent
		}
	case blocks.ItemCategoryShield:
		if id == data.ShieldLangstonShell {
			return 20
		}
		if p := data.GetShield(id); p != nil {
			return p.CloakPercent
		}
	case blocks.ItemCategoryMechanical:
		if id == data.MechMultiCargoPod {
			return 20
		}
	case blocks.ItemCategoryBeamWeapon:
		if id == data.BeamMultiContainedMunition {
			return 20
		}
	case blocks.ItemCategoryEngine:
		if id == data.EngineEnigmaPulsar {
			return 20
		}
	case blocks.ItemCategoryMiningRobot:
		switch id {
		case data.MiningAlien:
			return 60
		case data.MiningOrbitalAdj:
			return 50
		}
	}
	return 0
}

// HasCloak returns true if this design has any cloaking device.
func (d *DesignEntity) HasCloak() bool {
	return d.GetCloakPercent() > 0
}

// GetTachyonCount returns the number of Tachyon Detectors equipped on this design.
// Tachyon Detectors reduce the effective cloaking of enemy fleets.
func (d *DesignEntity) GetTachyonCount() int {
	if d.designBlock == nil {
		return 0
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count > 0 && slot.Category == blocks.ItemCategoryElectrical {
			if slot.ItemId+1 == data.ElecTachyonDetector {
				return slot.Count
			}
		}
	}
	return 0
}

// HasTachyonDetector returns true if this design has any Tachyon Detectors.
func (d *DesignEntity) HasTachyonDetector() bool {
	return d.GetTachyonCount() > 0
}

// GetMinesweepRate returns how many mines this design sweeps per year: for each beam weapon that is not a sapper,
// its power multiplied by the square of its range. Gatlings count for a range of 4, and starbases see one further.
func (d *DesignEntity) GetMinesweepRate() int {
	total := 0
	for _, item := range d.ItemsByCategory(blocks.ItemCategoryBeamWeapon) {
		beam := data.GetBeamWeapon(item.ItemID)
		if beam == nil || beam.IsSapper {
			continue
		}
		reach := beam.Range
		if beam.IsGatling {
			reach = 4
		}
		if d.IsStarbase {
			reach++
		}
		total += beam.Power * reach * reach * item.Count
	}
	return total
}

// HasMinesweep returns true if this design can sweep mines.
func (d *DesignEntity) HasMinesweep() bool {
	return d.GetMinesweepRate() > 0
}

// GetEngine returns the engine equipped on this design.
// Returns nil if no engine is equipped (shouldn't happen for valid designs).
func (d *DesignEntity) GetEngine() *data.Engine {
	if d.designBlock == nil {
		return nil
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count > 0 && slot.Category == blocks.ItemCategoryEngine {
			return data.GetEngine(slot.ItemId + 1)
		}
	}
	return nil
}

// GetTotalShieldValue returns the total shield strength for this design.
// This is the sum of (shield value * count) for all equipped shields, and for the armors that are shields too.
// See ShieldsFor for what the race of the owner adds.
func (d *DesignEntity) GetTotalShieldValue() int {
	if d.designBlock == nil {
		return 0
	}

	total := 0
	for _, slot := range d.designBlock.Slots {
		switch slot.Category {
		case blocks.ItemCategoryShield:
			if shield := data.GetShield(slot.ItemId + 1); shield != nil {
				total += shield.ShieldValue * slot.Count
			}
		case blocks.ItemCategoryArmor:
			if armor := data.GetArmor(slot.ItemId + 1); armor != nil {
				total += armor.ShieldValue * slot.Count
			}
		}
	}
	return total
}

// ShieldsFor is GetTotalShieldValue with the traits of the owner: Regenerating Shields are 40% stronger.
// (DpShieldOfShdef in util.c)
func (d *DesignEntity) ShieldsFor(owner *PlayerEntity) int {
	total := d.GetTotalShieldValue()
	if owner.HasLRT(blocks.LRTRegeneratingShields) {
		total += total * 2 / 5
	}
	return min(total, 0xFFFF)
}

// MassDriver returns the warp of the best mass driver, 0 without any. double is true when there are two of them: they
// throw one warp faster without danger. (IWarpMAFromLppl in planet.c)
func (d *DesignEntity) MassDriver() (warp int, double bool) {
	if d.designBlock == nil {
		return 0, false
	}
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryOrbital {
			continue
		}
		driver := data.GetOrbital(slot.ItemId + 1)
		switch {
		case driver == nil || !driver.IsMassDriver || driver.WarpSpeed < warp:
		case driver.WarpSpeed == warp:
			double = true
		default:
			warp, double = driver.WarpSpeed, false
		}
	}
	return warp, double
}

// GetTotalArmorValue returns the total armor for this design.
// This includes hull armor plus equipped armor items. See ArmorFor for what the race of the owner changes.
func (d *DesignEntity) GetTotalArmorValue() int {
	return d.totalArmor(1)
}

// ArmorFor is GetTotalArmorValue with the traits of the owner: with Regenerating Shields, the armor items are worth
// half. (UpdateShdefCost in util.c)
func (d *DesignEntity) ArmorFor(owner *PlayerEntity) int {
	if owner.HasLRT(blocks.LRTRegeneratingShields) {
		return d.totalArmor(2)
	}
	return d.totalArmor(1)
}

func (d *DesignEntity) totalArmor(armorDivisor int) int {
	total := 0

	// Base hull armor
	if hull := d.Hull(); hull != nil {
		total += hull.Armor
	}

	if d.designBlock == nil {
		return total
	}

	// Add equipped armor
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryArmor {
			continue
		}

		armor := data.GetArmor(slot.ItemId + 1)
		if armor != nil {
			total += armor.ArmorValue * slot.Count / armorDivisor
		}
	}

	// Some shields also provide armor (Croby Sharmor, Langston Shell)
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryShield {
			continue
		}

		shield := data.GetShield(slot.ItemId + 1)
		if shield != nil && shield.ArmorValue > 0 {
			total += shield.ArmorValue * slot.Count
		}
	}

	// Multi Cargo Pod also provides armor
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMechanical {
			continue
		}

		mech := data.GetMechanical(slot.ItemId + 1)
		if mech != nil && mech.ArmorValue > 0 {
			total += mech.ArmorValue * slot.Count
		}
	}

	return total
}

// GetCargoCapacity returns the total cargo capacity for this design.
// This includes hull cargo capacity plus cargo pods.
func (d *DesignEntity) GetCargoCapacity() int {
	total := 0

	// Base hull cargo
	if hull := d.Hull(); hull != nil {
		total += hull.CargoCapacity
	}

	if d.designBlock == nil {
		return total
	}

	// Add cargo pods
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMechanical {
			continue
		}

		mech := data.GetMechanical(slot.ItemId + 1)
		if mech != nil && mech.CargoCapacity > 0 {
			total += mech.CargoCapacity * slot.Count
		}
	}

	return total
}

// GetFuelCapacity returns the total fuel capacity for this design.
// This includes hull fuel capacity plus fuel tanks and Anti-matter Generators.
func (d *DesignEntity) GetFuelCapacity() int {
	total := 0

	// Base hull fuel
	if hull := d.Hull(); hull != nil {
		total += hull.FuelCapacity
	}

	if d.designBlock == nil {
		return total
	}

	// Add fuel tanks
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMechanical {
			continue
		}

		mech := data.GetMechanical(slot.ItemId + 1)
		if mech != nil && mech.FuelCapacity > 0 {
			total += mech.FuelCapacity * slot.Count
		}
	}
	for _, item := range d.ItemsByCategory(blocks.ItemCategoryElectrical) {
		if part := data.GetElectrical(item.ItemID); part != nil {
			total += part.FuelCapacity * item.Count
		}
	}

	return total
}

// GetMiningRate returns the total mining rate for this design.
// Only applies to ships with mining robots equipped.
func (d *DesignEntity) GetMiningRate() int {
	if d.designBlock == nil {
		return 0
	}

	total := 0
	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMiningRobot {
			continue
		}

		robot := data.GetMiningRobot(slot.ItemId + 1)
		if robot != nil {
			total += robot.MiningRate * slot.Count
		}
	}

	return total
}

// HasMining returns true if this design has mining capability.
func (d *DesignEntity) HasMining() bool {
	return d.GetMiningRate() > 0
}

// GetMinelayingRate returns the mines per year this design can lay, by mine type. The hulls of mine layers
// lay twice as many, and the Multi Contained Munition lays normal mines too.
// Returns (normal, heavy, speed) mine laying rates.
func (d *DesignEntity) GetMinelayingRate() (normal, heavy, speed int) {
	if d.designBlock == nil {
		return 0, 0, 0
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMineLayer {
			continue
		}

		layer := data.GetMineLayer(slot.ItemId + 1)
		if layer == nil {
			continue
		}

		rate := layer.MinesPerYear * slot.Count
		switch layer.MineType {
		case "Normal":
			normal += rate
		case "Heavy":
			heavy += rate
		case "Speed":
			speed += rate
		}
	}

	for _, item := range d.ItemsByCategory(blocks.ItemCategoryBeamWeapon) {
		if item.ItemID == data.BeamMultiContainedMunition {
			normal += munitionMines * item.Count
		}
	}
	if d.HullId == data.HullMiniMineLayer || d.HullId == data.HullSuperMineLayer {
		normal, heavy, speed = 2*normal, 2*heavy, 2*speed
	}
	return normal, heavy, speed
}

// munitionMines is what a Multi Contained Munition lays per year.
const munitionMines = 40

// HasMinelaying returns true if this design can lay mines.
func (d *DesignEntity) HasMinelaying() bool {
	n, h, s := d.GetMinelayingRate()
	return n > 0 || h > 0 || s > 0
}

// CanColonize returns true if this design has a colonization module.
func (d *DesignEntity) CanColonize() bool {
	if d.designBlock == nil {
		return false
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMechanical {
			continue
		}

		mech := data.GetMechanical(slot.ItemId + 1)
		if mech != nil && mech.Colonizer {
			return true
		}
	}
	return false
}

// CanBuildStarbase returns true if this design has an orbital construction module.
func (d *DesignEntity) CanBuildStarbase() bool {
	if d.designBlock == nil {
		return false
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryMechanical {
			continue
		}

		mech := data.GetMechanical(slot.ItemId + 1)
		if mech != nil && mech.OrbitalBuild {
			return true
		}
	}
	return false
}

// GetBombCapability returns bomb stats for this design.
// Returns total kill rate (min colonists killed per bomb run) and structure kill rate.
func (d *DesignEntity) GetBombCapability() (killRate, structureKill int, hasSmart bool) {
	if d.designBlock == nil {
		return 0, 0, false
	}

	for _, slot := range d.designBlock.Slots {
		if slot.Count == 0 || slot.Category != blocks.ItemCategoryBomb {
			continue
		}

		bomb := data.GetBomb(slot.ItemId + 1)
		if bomb == nil {
			continue
		}

		killRate += bomb.KillRate * slot.Count
		structureKill += bomb.StructureKill * slot.Count
		if bomb.IsSmart {
			hasSmart = true
		}
	}

	return killRate, structureKill, hasSmart
}

// HasBombs returns true if this design has bombing capability.
func (d *DesignEntity) HasBombs() bool {
	k, _, _ := d.GetBombCapability()
	return k > 0
}

// DesignMap is a convenience type for looking up designs by slot.
type DesignMap map[int]*DesignEntity
