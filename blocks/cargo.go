package blocks

import (
	"github.com/neper-stars/houston/encoding"
)

// CargoTransfer is the content of the blocks that move cargo between a fleet
// and something else at the same place as soon as they are read (Types 1, 2 and 25).
//
// Format:
//
//	Bytes 0-1: Fleet ID, or the ID of the planet that gives to a fleet of another player
//	Bytes 2-3: Target ID (planet, fleet or object), CargoTransferToSpace for what is thrown away
//	Byte 4:    Object types: target in bits 4-7, first one in bits 0-3
//	           (1=planet, 2=fleet, 4=space, 8=packet or salvage, same values as the waypoint targets)
//	Byte 5:    Bitmask of the cargo types that follow
//	           (bit 0=Ironium, 1=Boranium, 2=Germanium, 3=Colonists, 4=Fuel)
//	Bytes 6+:  One signed amount for each bit set in the mask
//
// Amounts are 1 byte long in Type 1, 2 in Type 2 and 4 in Type 25. They are
// positive when the fleet receives the cargo, negative when it gives it.
type CargoTransfer struct {
	FleetNumber  int // Fleet performing the transfer (fleet ID, 0-indexed)
	TargetNumber int // Target planet, fleet or object ID (0-indexed)
	TaskByte     int // Object types of the target and of the fleet
	CargoMask    int // Bitmask of cargo types present

	// Cargo amounts in kT (mg for the fuel)
	Ironium   int
	Boranium  int
	Germanium int
	Colonists int
	Fuel      int
}

// CargoTransferToSpace is the TargetNumber when a fleet throws its cargo away.
const CargoTransferToSpace = 0xFFFF

// CargoTransferTaskByte returns the TaskByte of a transfer between a fleet and
// a target of one of the types of the waypoint targets.
func CargoTransferTaskByte(targetType int) int {
	return targetType<<4 | WaypointTargetFleet
}

func (c *CargoTransfer) amounts() [TransportCargoTypeCount]*int {
	return [TransportCargoTypeCount]*int{&c.Ironium, &c.Boranium, &c.Germanium, &c.Colonists, &c.Fuel}
}

func (c *CargoTransfer) decode(data []byte, amountSize int) {
	if len(data) < 6 {
		return
	}
	c.FleetNumber = int(encoding.Read16(data, 0))
	c.TargetNumber = int(encoding.Read16(data, 2))
	c.TaskByte = int(data[4])
	c.CargoMask = int(data[5])

	offset := 6
	for i, amount := range c.amounts() {
		if c.CargoMask&(1<<i) == 0 || offset+amountSize > len(data) {
			continue
		}
		switch amountSize {
		case 1:
			*amount = int(int8(data[offset]))
		case 2:
			*amount = int(int16(encoding.Read16(data, offset))) //nolint:gosec // signed value
		default:
			*amount = int(int32(encoding.Read32(data, offset))) //nolint:gosec // signed value
		}
		offset += amountSize
	}
}

func (c *CargoTransfer) encode(amountSize int) []byte {
	data := make([]byte, 6, 6+amountSize*TransportCargoTypeCount)
	encoding.Write16(data, 0, uint16(c.FleetNumber))
	encoding.Write16(data, 2, uint16(c.TargetNumber))
	data[4] = byte(c.TaskByte)
	data[5] = byte(c.CargoMask)
	for i, amount := range c.amounts() {
		if c.CargoMask&(1<<i) == 0 {
			continue
		}
		for i := range amountSize {
			data = append(data, byte(*amount>>(8*i)))
		}
	}
	return data
}

// SourceType returns WaypointTargetFleet, or WaypointTargetPlanet when
// FleetNumber is the ID of a planet.
func (c *CargoTransfer) SourceType() int {
	return c.TaskByte & 0xF
}

// TargetType returns one of the types of the waypoint targets.
func (c *CargoTransfer) TargetType() int {
	return c.TaskByte >> 4
}

// IsLoad returns true if the fleet receives some cargo from the target.
// Transfers between two fleets can go both ways.
func (c *CargoTransfer) IsLoad() bool {
	for _, amount := range c.amounts() {
		if *amount > 0 {
			return true
		}
	}
	return false
}

// IsUnload returns true if the fleet gives some cargo to the target.
func (c *CargoTransfer) IsUnload() bool {
	for _, amount := range c.amounts() {
		if *amount < 0 {
			return true
		}
	}
	return false
}

// HasIronium returns true if ironium is being transferred
func (c *CargoTransfer) HasIronium() bool { return c.CargoMask&(1<<CargoIronium) != 0 }

// HasBoranium returns true if boranium is being transferred
func (c *CargoTransfer) HasBoranium() bool { return c.CargoMask&(1<<CargoBoranium) != 0 }

// HasGermanium returns true if germanium is being transferred
func (c *CargoTransfer) HasGermanium() bool { return c.CargoMask&(1<<CargoGermanium) != 0 }

// HasColonists returns true if colonists are being transferred
func (c *CargoTransfer) HasColonists() bool { return c.CargoMask&(1<<CargoColonists) != 0 }

// HasFuel returns true if fuel is being transferred
func (c *CargoTransfer) HasFuel() bool { return c.CargoMask&(1<<CargoFuel) != 0 }

// ManualSmallLoadUnloadTaskBlock represents small load/unload task (Type 1)
// Used for cargo transfers where all amounts are between -127 and 127.
type ManualSmallLoadUnloadTaskBlock struct {
	GenericBlock
	CargoTransfer
}

// NewManualSmallLoadUnloadTaskBlock creates a ManualSmallLoadUnloadTaskBlock from a GenericBlock
func NewManualSmallLoadUnloadTaskBlock(b GenericBlock) *ManualSmallLoadUnloadTaskBlock {
	block := &ManualSmallLoadUnloadTaskBlock{GenericBlock: b}
	block.decode(b.Decrypted, 1)
	return block
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (b *ManualSmallLoadUnloadTaskBlock) Encode() []byte {
	return b.encode(1)
}

// ManualMediumLoadUnloadTaskBlock represents medium load/unload task (Type 2)
// Used for cargo transfers where all amounts are between -32767 and 32767.
type ManualMediumLoadUnloadTaskBlock struct {
	GenericBlock
	CargoTransfer
}

// NewManualMediumLoadUnloadTaskBlock creates a ManualMediumLoadUnloadTaskBlock from a GenericBlock
func NewManualMediumLoadUnloadTaskBlock(b GenericBlock) *ManualMediumLoadUnloadTaskBlock {
	block := &ManualMediumLoadUnloadTaskBlock{GenericBlock: b}
	block.decode(b.Decrypted, 2)
	return block
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (b *ManualMediumLoadUnloadTaskBlock) Encode() []byte {
	return b.encode(2)
}

// ManualLargeLoadUnloadTaskBlock represents large load/unload task (Type 25)
// Used for cargo transfers with an amount over 32767.
type ManualLargeLoadUnloadTaskBlock struct {
	GenericBlock
	CargoTransfer
}

// NewManualLargeLoadUnloadTaskBlock creates a ManualLargeLoadUnloadTaskBlock from a GenericBlock
func NewManualLargeLoadUnloadTaskBlock(b GenericBlock) *ManualLargeLoadUnloadTaskBlock {
	block := &ManualLargeLoadUnloadTaskBlock{GenericBlock: b}
	block.decode(b.Decrypted, 4)
	return block
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (b *ManualLargeLoadUnloadTaskBlock) Encode() []byte {
	return b.encode(4)
}
