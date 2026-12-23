package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
)

const maxTransfer = 0x7FFF

// Cargo is an amount of each type of cargo, in kT (mg for the fuel). One kT of
// colonists is 100 people.
type Cargo struct {
	Ironium, Boranium, Germanium, Colonists, Fuel int
}

// TransferCargo moves cargo right now, before the fleets move, between a fleet
// and a planet or another fleet at the same place. Positive amounts are loaded
// into the fleet, negative ones are given to the target.
func (f *File) TransferCargo(fleet int, with Target, cargo Cargo) error {
	c := blocks.CargoTransfer{
		TargetNumber: with.id,
		TaskByte:     blocks.CargoTransferTaskByte(with.kind),
		Ironium:      cargo.Ironium,
		Boranium:     cargo.Boranium,
		Germanium:    cargo.Germanium,
		Colonists:    cargo.Colonists,
		Fuel:         cargo.Fuel,
	}
	err := f.checkFleet(fleet)
	switch with.kind {
	case blocks.WaypointTargetPlanet:
		err = errors.Join(err, inRange("planet", with.id, 0, maxPlanetID))
	case blocks.WaypointTargetFleet:
		err = errors.Join(err, inRange("target fleet", with.id, 0, maxFleetNumber), inRange("target owner", with.owner, 0, 15))
		c.TargetNumber = fleetID(with.owner, with.id)
	default:
		err = errors.Join(err, fmt.Errorf("%w: cargo transfer without planet or fleet", ErrInvalidOrder))
	}

	small := true
	for i, amount := range []int{cargo.Ironium, cargo.Boranium, cargo.Germanium, cargo.Colonists, cargo.Fuel} {
		err = errors.Join(err, inRange("cargo amount", amount, -maxTransfer, maxTransfer))
		if amount != 0 {
			c.CargoMask |= 1 << i
		}
		if amount < -0x7F || amount > 0x7F {
			small = false
		}
	}
	if c.CargoMask == 0 {
		err = errors.Join(err, fmt.Errorf("%w: empty cargo transfer", ErrInvalidOrder))
	}
	if err != nil {
		return err
	}

	c.FleetNumber = fleetID(f.Player(), fleet)
	if small {
		b := blocks.ManualSmallLoadUnloadTaskBlock{CargoTransfer: c}
		f.add(blocks.ManualSmallLoadUnloadTaskBlockType, b.Encode())
		return nil
	}
	b := blocks.ManualMediumLoadUnloadTaskBlock{CargoTransfer: c}
	f.add(blocks.ManualMediumLoadUnloadTaskBlockType, b.Encode())
	return nil
}

// fleetID is the 16-bit identifier of a fleet.
func fleetID(owner, number int) int {
	return owner<<9 | number
}
