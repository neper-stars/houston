package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/encoding"
)

const (
	maxStarbaseDesign = 9
	maxDesignName     = 31
	picturesPerHull   = 4
)

type designKey struct {
	starbase bool
	number   int
}

// Part is what a slot of a design contains.
type Part struct {
	Category uint16 // One of the blocks.ItemCategory constants
	ID       int    // ID of the part in the data package, starting at 1
	Count    int
}

// Design describes a ship or a starbase.
type Design struct {
	Name    string
	Hull    int    // One of the data.Hull constants
	Picture int    // 0 to 3
	Parts   []Part // One per slot of the hull, in order. A zero Part is an empty slot.
}

// CreateDesign adds a ship or starbase design with an unused number: 0 to 15 for
// ships, 0 to 9 for starbases. It can be built the same turn.
//
// The host accepts designs with parts reserved to other races, so the rules of
// the design screen are checked here.
func (f *File) CreateDesign(number int, d Design) error {
	key := designKey{data.IsStarbaseHull(d.Hull), number}
	if _, exists := f.designs[key]; exists {
		return fmt.Errorf("%w: design %d already exists", ErrInvalidOrder, number)
	}
	return f.writeDesign(key, d, true)
}

// ChangeDesign replaces a design when nothing built with it exists.
func (f *File) ChangeDesign(number int, d Design) error {
	key := designKey{data.IsStarbaseHull(d.Hull), number}
	if used, exists := f.designs[key]; !exists || used {
		return fmt.Errorf("%w: design %d does not exist or is in use", ErrInvalidOrder, number)
	}
	return f.writeDesign(key, d, false)
}

// DeleteDesign removes a design. The ships of this design are destroyed.
func (f *File) DeleteDesign(number int, starbase bool) error {
	key := designKey{starbase, number}
	if _, exists := f.designs[key]; !exists {
		return fmt.Errorf("%w: design %d does not exist", ErrInvalidOrder, number)
	}
	b := blocks.DesignChangeBlock{OwnerPlayerId: f.Player(), IsDelete: true, DesignToDelete: number, IsStarbase: starbase}
	f.add(blocks.DesignChangeBlockType, b.Encode())
	delete(f.designs, key)
	return nil
}

func (f *File) writeDesign(key designKey, d Design, isNew bool) error {
	last := maxDesignSlot
	if key.starbase {
		last = maxStarbaseDesign
	}
	if err := errors.Join(
		inRange("design number", key.number, 0, last),
		f.CheckDesign(d),
	); err != nil {
		return err
	}
	hull := data.GetHull(d.Hull)
	design := blocks.DesignBlock{
		IsFullDesign: true,
		IsStarbase:   key.starbase,
		DesignNumber: key.number,
		HullId:       d.Hull,
		Pic:          firstPicture(d.Hull) + d.Picture,
		Armor:        hull.Armor,
		TurnDesigned: f.Turn(),
		Slots:        make([]blocks.DesignSlot, len(hull.Slots)),
		Name:         d.Name,
	}
	for i, p := range d.Parts {
		if p.Count > 0 {
			design.Slots[i] = blocks.DesignSlot{Category: p.Category, ItemId: p.ID - 1, Count: p.Count}
			design.Armor += p.Count * armorOf(p)
		}
	}
	b := blocks.DesignChangeBlock{OwnerPlayerId: f.Player(), Design: &design, IsNew: isNew}
	f.add(blocks.DesignChangeBlockType, b.Encode())
	f.designs[key] = false
	return nil
}

// CheckDesign tells if the player can make this design now. It returns an
// ErrInvalidOrder explaining every problem otherwise.
func (f *File) CheckDesign(d Design) error {
	hull := data.GetHull(d.Hull)
	if hull == nil {
		return fmt.Errorf("%w: unknown hull %d", ErrInvalidOrder, d.Hull)
	}
	err := errors.Join(
		inRange("length of the design name", encoding.Length(d.Name), 1, maxDesignName),
		inRange("picture", d.Picture, 0, picturesPerHull-1),
		inRange("number of slots used", len(d.Parts), 0, len(hull.Slots)),
	)
	if !f.race.CanUseHull(d.Hull) || !hull.Tech().CanBuildWith(f.tech) {
		err = errors.Join(err, fmt.Errorf("%w: hull %s not available", ErrInvalidOrder, hull.Name))
	}
	for i, slot := range hull.Slots {
		var p Part
		if i < len(d.Parts) {
			p = d.Parts[i]
		}
		least := 0
		if slot.Category == data.SlotEngine {
			least = slot.MaxItems // ships need all their engines
		}
		err = errors.Join(err, inRange(fmt.Sprintf("number of parts in slot %d", i), p.Count, least, slot.MaxItems))
		if p.Count <= 0 {
			continue
		}
		tech, exists := data.PartTech(p.Category, p.ID)
		switch {
		case !exists:
			err = errors.Join(err, fmt.Errorf("%w: unknown part %d of category %#x", ErrInvalidOrder, p.ID, p.Category))
		case !slot.Accepts(p.Category):
			err = errors.Join(err, fmt.Errorf("%w: slot %d does not accept category %#x", ErrInvalidOrder, i, p.Category))
		case !f.race.CanUsePart(p.Category, p.ID) || !tech.CanBuildWith(f.tech):
			err = errors.Join(err, fmt.Errorf("%w: part %d of category %#x not available", ErrInvalidOrder, p.ID, p.Category))
		case !fits(hull, p):
			err = errors.Join(err, fmt.Errorf("%w: part %d of category %#x does not fit on a %s", ErrInvalidOrder, p.ID, p.Category, hull.Name))
		}
	}
	return err
}

// fits is false for the parts that the ship designer refuses on some hulls, whatever their slots. (FTrackSlot and
// FillBuildPartsLB in buildui.c)
func fits(hull *data.Hull, p Part) bool {
	switch {
	case p.Category == blocks.ItemCategoryEngine && p.ID == data.EngineSettlersDelight:
		return hull.ID == data.HullMiniColonyShip
	case p.Category == blocks.ItemCategoryMechanical && p.ID == data.MechOrbitalConstructionModule:
		return hull.ID == data.HullColonyShip
	case p.Category == blocks.ItemCategoryElectrical && p.ID == data.ElecTransportCloaking:
		return !hull.Armed()
	case p.Category == blocks.ItemCategoryElectrical && (p.ID == data.ElecTachyonDetector || p.ID == data.ElecAntiMatterGenerator):
		return !hull.IsStarbase
	}
	return true
}

// firstPicture returns the first of the four pictures of a hull. The pictures of
// the Nubian and of the two morphs are in the opposite order of their hulls.
func firstPicture(hull int) int {
	if hull >= data.HullNubian && hull <= data.HullMetaMorph {
		hull = data.HullNubian + data.HullMetaMorph - hull
	}
	return hull * picturesPerHull
}

func armorOf(p Part) int {
	switch p.Category {
	case blocks.ItemCategoryArmor:
		return data.GetArmor(p.ID).ArmorValue
	case blocks.ItemCategoryShield:
		return data.GetShield(p.ID).ArmorValue
	case blocks.ItemCategoryMechanical:
		return data.GetMechanical(p.ID).ArmorValue
	}
	return 0
}
