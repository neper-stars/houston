package orders

import (
	"errors"

	"github.com/neper-stars/houston/blocks"
)

// Research fields.
const (
	Energy = iota
	Weapons
	Propulsion
	Construction
	Electronics
	Biotechnology
	// SameField is only valid as the next field: keep researching the current one.
	SameField
	// LowestField is only valid as the next field: research the lowest one.
	LowestField
)

const (
	maxPlanetID   = 0x7FF
	maxQueueCount = 1020 // largest quantity the game interface accepts
	maxQueueItem  = 0x3F
)

// Research sets the share of resources spent on research, the field being
// researched and the one that follows it.
func (f *File) Research(percent, current, next int) error {
	if err := errors.Join(
		inRange("research percentage", percent, 0, 100),
		inRange("current research field", current, Energy, Biotechnology),
		inRange("next research field", next, Energy, LowestField),
	); err != nil {
		return err
	}
	b := blocks.ResearchChangeBlock{BudgetPercent: percent, CurrentField: current, NextField: next}
	f.add(blocks.ResearchChangeBlockType, b.Encode())
	return nil
}

// Production replaces the whole production queue of a planet. To keep an item
// that is partly built, give it back with its CompletePercent.
func (f *File) Production(planetID int, items []blocks.QueueItem) error {
	if err := inRange("planet", planetID, 0, maxPlanetID); err != nil {
		return err
	}
	for _, it := range items {
		if err := errors.Join(
			inRange("queue item", it.ItemId, 0, maxQueueItem),
			inRange("queue quantity", it.Count, 1, maxQueueCount),
			inRange("queue item completion", it.CompletePercent, 0, 0xFFF),
		); err != nil {
			return err
		}
	}
	b := blocks.ProductionQueueChangeBlock{PlanetId: planetID, Items: items}
	f.add(blocks.ProductionQueueChangeBlockType, b.Encode())
	return nil
}
