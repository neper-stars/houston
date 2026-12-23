package blocks

import "github.com/neper-stars/houston/encoding"

// ResearchChangeBlock represents a research priority change (Type 34)
//
// Format (2 bytes):
//
//	Byte 0: Research budget percentage (0-100)
//	Byte 1: (next_field << 4) | current_field
//	        High nibble = next research field (0-5)
//	        Low nibble = current research field (0-5)
type ResearchChangeBlock struct {
	GenericBlock

	BudgetPercent int // Research budget percentage (0-100)
	CurrentField  int // Current research field (0-5)
	NextField     int // Next research field after current completes (0-5)
}

// NewResearchChangeBlock creates a ResearchChangeBlock from a GenericBlock
func NewResearchChangeBlock(b GenericBlock) *ResearchChangeBlock {
	rcb := &ResearchChangeBlock{GenericBlock: b}
	rcb.decode()
	return rcb
}

func (rcb *ResearchChangeBlock) decode() {
	data := rcb.Decrypted
	if len(data) < 2 {
		return
	}

	rcb.BudgetPercent = int(data[0])
	rcb.NextField = int((data[1] >> 4) & 0x0F)
	rcb.CurrentField = int(data[1] & 0x0F)
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (rcb *ResearchChangeBlock) Encode() []byte {
	data := make([]byte, 2)
	data[0] = byte(rcb.BudgetPercent)
	data[1] = byte((rcb.NextField&0x0F)<<4) | byte(rcb.CurrentField&0x0F)
	return data
}

// PlanetChangeBlock represents planet settings changes (Type 35)
//
// Format (6 bytes):
//
//	Bytes 0-1: Planet ID (uint16 LE)
//	Bytes 2-5: Packed settings (uint32 LE)
//	           Bit 0:      fNoResearch - Contribute leftover to research (1=yes)
//	           Bits 1-10:  Packet destination planet ID + 1 (0 = none)
//	           Bits 11-14: iWarpFling - Packet fling warp speed - 4
//	           Bits 15-24: Route destination planet ID + 1 (0 = no route)
//
// The host crashes when a new fleet follows a route to a planet that does not exist.
type PlanetChangeBlock struct {
	GenericBlock

	PlanetId            int  // Planet ID
	ContributeLeftover  bool // "Contribute only leftover resources to research" (fNoResearch bit 0)
	PacketDestinationId int  // Planet ID the mass driver sends packets to (-1 = none)
	PacketWarpSpeed     int  // Packet fling warp speed (4 when there is no mass driver)
	RouteDestinationId  int  // Route destination planet ID (-1 = no route)
}

const packetWarpBase = 4 // lowest packet speed that can be stored

// NewPlanetChangeBlock creates a PlanetChangeBlock from a GenericBlock
func NewPlanetChangeBlock(b GenericBlock) *PlanetChangeBlock {
	pcb := &PlanetChangeBlock{GenericBlock: b}
	pcb.decode()
	return pcb
}

func (pcb *PlanetChangeBlock) decode() {
	data := pcb.Decrypted
	if len(data) < 6 {
		return
	}

	// Bytes 0-1: Planet ID (uint16 LE)
	pcb.PlanetId = int(data[0]) | (int(data[1]) << 8)

	// Bytes 2-5: Packed settings (uint32 LE)
	settings := int(encoding.Read32(data, 2))
	pcb.ContributeLeftover = (settings & 0x01) != 0            // Bit 0
	pcb.PacketDestinationId = (settings>>1)&0x3FF - 1          // Bits 1-10 (10 bits)
	pcb.PacketWarpSpeed = (settings>>11)&0x0F + packetWarpBase // Bits 11-14 (4 bits)
	pcb.RouteDestinationId = (settings>>15)&0x3FF - 1          // Bits 15-24 (10 bits)
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (pcb *PlanetChangeBlock) Encode() []byte {
	data := make([]byte, 6)

	// Bytes 0-1: Planet ID (uint16 LE)
	data[0] = byte(pcb.PlanetId & 0xFF)
	data[1] = byte((pcb.PlanetId >> 8) & 0xFF)

	// Bytes 2-5: Packed settings (uint32 LE)
	var settings int
	if pcb.ContributeLeftover {
		settings |= 0x01 // Bit 0
	}
	settings |= ((pcb.PacketDestinationId + 1) & 0x3FF) << 1              // Bits 1-10
	settings |= (max(0, pcb.PacketWarpSpeed-packetWarpBase) & 0x0F) << 11 // Bits 11-14
	settings |= ((pcb.RouteDestinationId + 1) & 0x3FF) << 15              // Bits 15-24
	encoding.Write32(data, 2, uint32(settings))

	return data
}

// ChangePasswordBlock represents a password change request (Type 36)
//
// Format (4 bytes):
//
//	Bytes 0-3: New password hash (uint32 little-endian)
//	           Hash 0 = no password / remove password
//
// The hash is computed using HashRacePassword() from the password package.
type ChangePasswordBlock struct {
	GenericBlock

	NewPasswordHash uint32 // New password hash (0 = no password)
}

// NewChangePasswordBlock creates a ChangePasswordBlock from a GenericBlock
func NewChangePasswordBlock(b GenericBlock) *ChangePasswordBlock {
	cpb := &ChangePasswordBlock{GenericBlock: b}
	cpb.decode()
	return cpb
}

func (cpb *ChangePasswordBlock) decode() {
	data := cpb.Decrypted
	if len(data) < 4 {
		return
	}

	cpb.NewPasswordHash = uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16 | uint32(data[3])<<24
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (cpb *ChangePasswordBlock) Encode() []byte {
	data := make([]byte, 4)
	data[0] = byte(cpb.NewPasswordHash & 0xFF)
	data[1] = byte((cpb.NewPasswordHash >> 8) & 0xFF)
	data[2] = byte((cpb.NewPasswordHash >> 16) & 0xFF)
	data[3] = byte((cpb.NewPasswordHash >> 24) & 0xFF)
	return data
}

// HasPassword returns true if this sets a password (hash != 0)
func (cpb *ChangePasswordBlock) HasPassword() bool {
	return cpb.NewPasswordHash != 0
}

// Diplomatic relation types
const (
	RelationNeutral = StoredRelationNeutral
	RelationFriend  = StoredRelationFriend
	RelationEnemy   = StoredRelationEnemy
)

// PlayersRelationChangeBlock represents diplomatic relation changes (Type 38)
//
// It has one byte per player of the game, in order: the relation of the player
// giving the order to this player (0=Neutral, 1=Friend, 2=Enemy). The byte of the
// player giving the order is 0.
type PlayersRelationChangeBlock struct {
	GenericBlock

	Relations []int // Relation to each player: 0=Neutral, 1=Friend, 2=Enemy
}

// NewPlayersRelationChangeBlock creates a PlayersRelationChangeBlock from a GenericBlock
func NewPlayersRelationChangeBlock(b GenericBlock) *PlayersRelationChangeBlock {
	prc := &PlayersRelationChangeBlock{GenericBlock: b}
	prc.decode()
	return prc
}

func (prc *PlayersRelationChangeBlock) decode() {
	prc.Relations = make([]int, len(prc.Decrypted))
	for i, relation := range prc.Decrypted {
		prc.Relations[i] = int(relation)
	}
}

// Encode returns the raw block data bytes (without the 2-byte block header).
func (prc *PlayersRelationChangeBlock) Encode() []byte {
	data := make([]byte, len(prc.Relations))
	for i, relation := range prc.Relations {
		data[i] = byte(relation)
	}
	return data
}
