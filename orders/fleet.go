package orders

import (
	"errors"
	"fmt"
	"sort"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/encoding"
)

const (
	maxDesignSlot = 15
	maxShips      = 0x7FFF
	maxFleetName  = 31
)

// MergeFleets moves all the ships of other fleets into a fleet. They must all
// be at the same place.
func (f *File) MergeFleets(into int, others ...int) error {
	err := f.checkFleet(into)
	if len(others) == 0 {
		err = errors.Join(err, fmt.Errorf("%w: no fleet to merge", ErrInvalidOrder))
	}
	for _, other := range others {
		err = errors.Join(err, f.checkFleet(other))
		if other == into {
			err = errors.Join(err, fmt.Errorf("%w: fleet %d merged into itself", ErrInvalidOrder, into))
		}
	}
	if err != nil {
		return err
	}
	b := blocks.FleetsMergeBlock{FleetNumber: into, FleetOwner: f.Player(), FleetsToMerge: others}
	f.add(blocks.FleetsMergeBlockType, b.Encode())
	return nil
}

// SplitFleet moves some ships of a fleet into a new one. The keys of ships are
// design slots. The host gives the new fleet the lowest number that no fleet of
// the player has when the order is executed, taking into account the previous
// merge and split orders of the file: the caller has to know it.
func (f *File) SplitFleet(fleet, newFleet int, ships map[int]int) error {
	moved := make(map[int]int, len(ships))
	for slot, count := range ships {
		moved[slot] = -count
	}
	transfer, err := f.shipTransfer(fleet, newFleet, moved)
	if err != nil {
		return err
	}
	split := blocks.FleetSplitBlock{FleetNumber: fleet, FleetOwner: f.Player()}
	f.add(blocks.FleetSplitBlockType, split.Encode())
	f.add(blocks.MoveShipsBlockType, transfer.Encode())
	return nil
}

// MoveShips exchanges ships between two fleets at the same place. The keys of
// ships are design slots. Positive counts go to the first fleet, negative ones
// to the other.
func (f *File) MoveShips(fleet, other int, ships map[int]int) error {
	b, err := f.shipTransfer(fleet, other, ships)
	if err != nil {
		return err
	}
	f.add(blocks.MoveShipsBlockType, b.Encode())
	return nil
}

func (f *File) shipTransfer(fleet, other int, ships map[int]int) (*blocks.MoveShipsBlock, error) {
	err := errors.Join(f.checkFleet(fleet), f.checkFleet(other))
	if fleet == other {
		err = errors.Join(err, fmt.Errorf("%w: ships moved inside fleet %d", ErrInvalidOrder, fleet))
	}
	b := &blocks.MoveShipsBlock{
		DestFleetNumber:   fleetID(f.Player(), fleet),
		SourceFleetNumber: fleetID(f.Player(), other),
	}
	for slot, count := range ships {
		err = errors.Join(err,
			inRange("design slot", slot, 0, maxDesignSlot),
			inRange("ship count", count, -maxShips, maxShips),
		)
		if count != 0 {
			b.ShipTransfers = append(b.ShipTransfers, blocks.ShipTransfer{DesignSlot: slot, Count: count})
		}
	}
	if len(b.ShipTransfers) == 0 {
		err = errors.Join(err, fmt.Errorf("%w: no ship to move", ErrInvalidOrder))
	}
	sort.Slice(b.ShipTransfers, func(i, j int) bool {
		return b.ShipTransfers[i].DesignSlot < b.ShipTransfers[j].DesignSlot
	})
	return b, err
}

// RenameFleet gives a name to a fleet.
func (f *File) RenameFleet(fleet int, name string) error {
	if err := errors.Join(
		f.checkFleet(fleet),
		inRange("length of the fleet name", encoding.Length(name), 1, maxFleetName),
	); err != nil {
		return err
	}
	b := blocks.RenameFleetBlock{FleetNumber: fleetID(f.Player(), fleet), NewName: name}
	f.add(blocks.RenameFleetBlockType, b.Encode())
	return nil
}
