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

	// MaxTemplateItems is how many lines the template of new colonies can have.
	MaxTemplateItems = 12

	maxDestinationID = 0x3FF - 1 // 10 bits, 0 means none
	minPacketWarp    = 5
	maxPacketWarp    = 16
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

// NoPlanet is the destination of planets without route or packet destination.
const NoPlanet = -1

// PlanetSettings are the settings of a planet besides its production queue.
type PlanetSettings struct {
	LeftoverToResearch bool // Only give the resources left after production to research
	RouteTo            int  // Planet new fleets are sent to, or NoPlanet
	PacketTo           int  // Planet the mass driver sends packets to, or NoPlanet
	PacketWarp         int  // Speed of the packets, ignored without destination
}

// Settings replaces the settings of a planet. The destinations must be planets of
// the game: the host crashes on a route to a planet that does not exist.
func (f *File) Settings(planetID int, s PlanetSettings) error {
	err := errors.Join(
		inRange("planet", planetID, 0, maxPlanetID),
		inRange("route destination", s.RouteTo, NoPlanet, maxDestinationID),
		inRange("packet destination", s.PacketTo, NoPlanet, maxDestinationID),
	)
	if s.PacketTo == NoPlanet {
		s.PacketWarp = 0
	} else {
		err = errors.Join(err, inRange("packet speed", s.PacketWarp, minPacketWarp, maxPacketWarp))
	}
	if err != nil {
		return err
	}
	b := blocks.PlanetChangeBlock{
		PlanetId:            planetID,
		ContributeLeftover:  s.LeftoverToResearch,
		PacketDestinationId: s.PacketTo,
		PacketWarpSpeed:     s.PacketWarp,
		RouteDestinationId:  s.RouteTo,
	}
	f.add(blocks.PlanetChangeBlockType, b.Encode())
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

// NewColonies replaces the default production template: what the host puts in the
// queue of each planet that the player colonizes or invades from now on. The items
// are only automatic ones. LeftoverToResearch is the setting of these planets.
func (f *File) NewColonies(leftoverToResearch bool, items []blocks.ZipProdQueueItem) error {
	if err := inRange("items of the template", len(items), 0, MaxTemplateItems); err != nil {
		return err
	}
	for _, it := range items {
		if err := errors.Join(
			inRange("template item", int(it.ItemType), 0, blocks.ProductionItemAutoPackets),
			inRange("template quantity", int(it.Quantity), 1, maxQueueCount),
		); err != nil {
			return err
		}
	}
	b := blocks.SaveAndSubmitBlock{ZipProd: blocks.ZipProdQueue{NoResearch: leftoverToResearch, Items: items}}
	f.add(blocks.SaveAndSubmitBlockType, b.Encode())
	return nil
}
