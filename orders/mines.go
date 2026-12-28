package orders

import (
	"fmt"

	"github.com/neper-stars/houston/blocks"
)

// DetonateMinefield says whether a minefield of the player detonates next year, and each year after that until another
// order. Only the Space Demolition race can do it, with its standard minefields.
func (f *File) DetonateMinefield(number int, detonate bool) error {
	kind, ok := f.minefields[number]
	switch {
	case !ok:
		return fmt.Errorf("%w: no minefield %d", ErrInvalidOrder, number)
	case kind != blocks.MinefieldTypeStandard:
		return fmt.Errorf("%w: minefield %d is not a standard one", ErrInvalidOrder, number)
	case f.race.PRT != blocks.PRTSpaceDemolition:
		return fmt.Errorf("%w: the race cannot detonate minefields", ErrInvalidOrder)
	}
	b := blocks.ObjectBlock{IsDetonateOrder: true, Number: number, Owner: f.Player(), ObjectType: blocks.ObjectTypeMinefield, Detonating: detonate}
	f.add(blocks.ObjectBlockType, b.Encode())
	return nil
}
