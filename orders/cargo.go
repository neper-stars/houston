package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
)

const (
	maxTransfer       = 0x7FFFFFFF
	maxSmallTransfer  = 0x7F
	maxMediumTransfer = 0x7FFF
)

// Cargo is an amount of each type of cargo, in kT (mg for the fuel). One kT of
// colonists is 100 people.
type Cargo struct {
	Ironium, Boranium, Germanium, Colonists, Fuel int
}

// TransferCargo moves cargo right now, before the fleets move, between a fleet
// and a planet, another fleet, a mineral packet or a salvage at the same place.
// Positive amounts are loaded into the fleet, negative ones are given to the
// target. Packets and salvages only have minerals.
func (f *File) TransferCargo(fleet int, with Target, cargo Cargo) error {
	c := blocks.CargoTransfer{
		FleetNumber:  fleetID(f.Player(), fleet),
		TargetNumber: with.id,
		TaskByte:     blocks.CargoTransferTaskByte(with.kind),
	}
	err := f.checkFleet(fleet)
	switch with.kind {
	case blocks.WaypointTargetPlanet:
		err = errors.Join(err, inRange("planet", with.id, 0, maxPlanetID))
	case blocks.WaypointTargetFleet:
		err = errors.Join(err, inRange("target fleet", with.id, 0, maxFleetNumber), inRange("target owner", with.owner, 0, 15))
		c.TargetNumber = fleetID(with.owner, with.id)
	case blocks.WaypointTargetWormhole:
		err = errors.Join(err, inRange("object", with.id, 0, maxObjectID))
		if cargo.Colonists != 0 || cargo.Fuel != 0 {
			err = errors.Join(err, fmt.Errorf("%w: something else than minerals transferred with an object", ErrInvalidOrder))
		}
	default:
		err = errors.Join(err, fmt.Errorf("%w: cargo transfer with nothing", ErrInvalidOrder))
	}

	return f.transfer(c, cargo, err)
}

// Jettison throws cargo of a fleet away right now. It is lost, but negative
// amounts take back what fleets threw away at the same place this year. The host
// does not check that there was so much, so the caller has to.
func (f *File) Jettison(fleet int, cargo Cargo) error {
	err := f.checkFleet(fleet)
	c := blocks.CargoTransfer{
		FleetNumber:  fleetID(f.Player(), fleet),
		TargetNumber: blocks.CargoTransferToSpace,
		TaskByte:     blocks.CargoTransferTaskByte(blocks.WaypointTargetDeepSpace),
	}
	lost := Cargo{Ironium: -cargo.Ironium, Boranium: -cargo.Boranium, Germanium: -cargo.Germanium, Colonists: -cargo.Colonists, Fuel: -cargo.Fuel}
	return f.transfer(c, lost, err)
}

// GiveMinerals gives minerals of a planet right now to a fleet of another
// player in orbit. What the fleet cannot hold stays on the planet.
func (f *File) GiveMinerals(planet int, to Target, ironium, boranium, germanium int) error {
	err := errors.Join(
		inRange("planet", planet, 0, maxPlanetID), inRange("target fleet", to.id, 0, maxFleetNumber), inRange("target owner", to.owner, 0, 15),
		inRange("ironium", ironium, 0, maxTransfer), inRange("boranium", boranium, 0, maxTransfer), inRange("germanium", germanium, 0, maxTransfer),
	)
	if to.kind != blocks.WaypointTargetFleet || to.owner == f.Player() {
		err = errors.Join(err, fmt.Errorf("%w: minerals not given to a fleet of another player", ErrInvalidOrder))
	}
	c := blocks.CargoTransfer{
		FleetNumber:  planet,
		TargetNumber: fleetID(to.owner, to.id),
		TaskByte:     to.kind<<4 | blocks.WaypointTargetPlanet,
	}
	return f.transfer(c, Cargo{Ironium: -ironium, Boranium: -boranium, Germanium: -germanium}, err)
}

// transfer adds the amounts, in the smallest block that can have them.
func (f *File) transfer(c blocks.CargoTransfer, cargo Cargo, err error) error {
	c.Ironium, c.Boranium, c.Germanium, c.Colonists, c.Fuel = cargo.Ironium, cargo.Boranium, cargo.Germanium, cargo.Colonists, cargo.Fuel
	largest := 0
	for i, amount := range []int{cargo.Ironium, cargo.Boranium, cargo.Germanium, cargo.Colonists, cargo.Fuel} {
		err = errors.Join(err, inRange("cargo amount", amount, -maxTransfer, maxTransfer))
		if amount != 0 {
			c.CargoMask |= 1 << i
		}
		largest = max(largest, amount, -amount)
	}
	if c.CargoMask == 0 {
		err = errors.Join(err, fmt.Errorf("%w: empty cargo transfer", ErrInvalidOrder))
	}
	if err != nil {
		return err
	}

	switch {
	case largest <= maxSmallTransfer:
		b := blocks.ManualSmallLoadUnloadTaskBlock{CargoTransfer: c}
		f.add(blocks.ManualSmallLoadUnloadTaskBlockType, b.Encode())
	case largest <= maxMediumTransfer:
		b := blocks.ManualMediumLoadUnloadTaskBlock{CargoTransfer: c}
		f.add(blocks.ManualMediumLoadUnloadTaskBlockType, b.Encode())
	default:
		b := blocks.ManualLargeLoadUnloadTaskBlock{CargoTransfer: c}
		f.add(blocks.ManualLargeLoadUnloadTaskBlockType, b.Encode())
	}
	return nil
}

// fleetID is the 16-bit identifier of a fleet.
func fleetID(owner, number int) int {
	return owner<<9 | number
}
