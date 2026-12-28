package blocks

import (
	"fmt"

	"github.com/neper-stars/houston/data"
)

// maxFleetDesignName is how much of the name of a design is kept before the "+" of a mixed fleet.
const maxFleetDesignName = 28

// PrimaryDesignSlot returns the design that gives its name and its picture to a fleet, and how many
// designs the fleet has. It is the most numerous one, the first of them when equal; a design of fuel
// transports counts for one ship less. hull gives the hull (data.Hull*) of a design slot.
// The slot is -1 without ships. This is IshdefPrimaryFromLpfl in the source of Stars!.
func PrimaryDesignSlot(shipCounts [16]int, hull func(slot int) int) (slot, designs int) {
	slot = -1
	most := 0
	for i, count := range shipCounts {
		if count <= 0 {
			continue
		}
		designs++
		if count > most {
			slot, most = i, count
			if h := hull(i); h == data.HullFuelTransport || h == data.HullSuperFuelXport {
				most--
			}
		}
	}
	return slot, designs
}

// DefaultFleetName returns the name of a fleet that the player did not name: "Scout #3", or "Scout+ #3"
// when it has several designs. fleetNumber is 0-based. An unknown design ("") gives "Fleet #3".
func DefaultFleetName(designName string, designs, fleetNumber int) string {
	if designName == "" {
		return fmt.Sprintf("Fleet #%d", fleetNumber+1)
	}
	if designs > 1 {
		if letters := []rune(designName); len(letters) > maxFleetDesignName {
			designName = string(letters[:maxFleetDesignName])
		}
		designName += "+"
	}
	return fmt.Sprintf("%s #%d", designName, fleetNumber+1)
}
