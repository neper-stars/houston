// Package orders writes the order files (.x1 to .x16) a player submits.
//
// It only needs what a real client has: the player's own .m file and the
// registration of the player's copy of the game. Orders are applied by the host
// in the order they are given here.
//
// The host does not report problems: an order it does not accept is ignored.
// Methods therefore check what they can and return ErrInvalidOrder, but the
// next .m file remains the only proof that an order was executed.
package orders

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/parser"
	"github.com/neper-stars/houston/store"
)

var (
	// ErrInvalidOrder is returned when the game would not accept an order.
	ErrInvalidOrder = errors.New("invalid order")
	// ErrNotTurnFile is returned when the data given to New is not a .m file.
	ErrNotTurnFile = errors.New("not a player turn file (.m)")
	// ErrNoRegistration is returned when a file has no registration block.
	ErrNoRegistration = errors.New("no registration block")
)

// maxOrdersSize is the largest size the 16-bit field of block 9 can hold.
const maxOrdersSize = 0xFFFF

// Registration identifies the copy of the game that writes the orders.
// The host flags players who share a serial number on different machines, so
// every player needs their own.
type Registration struct {
	serial       uint32
	hardwareHash [11]byte
}

// RegistrationFromOrderFile reads the registration from an order file saved
// earlier by the player's own copy of the game.
func RegistrationFromOrderFile(xFile []byte) (Registration, error) {
	var reg Registration
	blockList, err := parser.FileData(xFile).BlockList()
	if err != nil {
		return reg, err
	}
	for _, b := range blockList {
		if hash, ok := b.(blocks.FileHashBlock); ok && len(hash.HardwareHash) == len(reg.hardwareHash) {
			reg.serial = hash.SerialNumber
			copy(reg.hardwareHash[:], hash.HardwareHash)
			return reg, nil
		}
	}
	return reg, ErrNoRegistration
}

type encodedBlock struct {
	typeID blocks.BlockTypeID
	data   []byte
}

// File collects the orders of one player for one turn.
type File struct {
	header       blocks.FileHeader
	registration Registration
	orders       []encodedBlock
	messages     []encodedBlock // the game wants them after the orders, and does not count them in their size

	tech    data.TechRequirements
	race    data.RaceTraits
	designs map[designKey]bool // existing designs, true if some still exist

	battlePlans int // number of battle plans, including those created here

	minefields map[int]int // the types of those of the player, by number

	repairedHost bool
}

// New starts an order file for the turn contained in the player's .m file.
func New(mFile []byte, reg Registration) (*File, error) {
	blockList, err := parser.FileData(mFile).BlockList()
	if err != nil {
		return nil, err
	}
	// A .m file holds several turns when the player missed some: the orders are
	// for the last one.
	var header *blocks.FileHeader
	start := 0
	for i, b := range blockList {
		if h, ok := b.(blocks.FileHeader); ok {
			header = &h
			start = i
		}
	}
	if header == nil || header.FileType != blocks.FileTypeM {
		return nil, ErrNotTurnFile
	}

	f := &File{header: *header, registration: reg}
	f.header.FileType = blocks.FileTypeX
	// The generation counter must be the one of the .m file, or the host
	// refuses the file.
	f.header.Flags = header.Flags&(blocks.FlagGenMask|blocks.FlagCrippled) | blocks.FlagDone
	f.header.SetSalt(rand.Intn(blocks.MaxSaltValue)) //nolint:gosec // the salt is not a secret, it is stored in clear
	f.readPlayer(blockList[start:])
	return f, nil
}

// ForRepairedHost allows the orders that are only refused because of the bugs of
// the original host. stars-host, the reimplementation in C, has repaired them:
//   - the default battle plan can attack a single player.
func (f *File) ForRepairedHost() { f.repairedHost = true }

// readPlayer keeps what limits the designs and battle plans of the player.
func (f *File) readPlayer(turn []blocks.Block) {
	f.designs = make(map[designKey]bool)
	f.minefields = make(map[int]int)
	owners := store.FindDesignOwners(turn)
	for i, b := range turn {
		switch o := b.(type) {
		case blocks.PlayerBlock:
			if o.PlayerNumber == f.Player() {
				f.tech = data.TechRequirements(o.Tech)
				f.race = data.RaceTraits{PRT: o.PRT, LRT: o.LRT, MTItems: o.MTItems}
			}
		case blocks.DesignBlock:
			if owner, ok := owners[i]; ok && owner == f.Player() {
				f.designs[designKey{o.IsStarbase, o.DesignNumber}] = o.TotalRemaining > 0
			}
		case blocks.BattlePlanBlock:
			if o.OwnerPlayerId == f.Player() {
				f.battlePlans = max(f.battlePlans, o.PlanId+1)
			}
		case blocks.ObjectBlock:
			if !o.IsCountObject && o.ObjectType == blocks.ObjectTypeMinefield && o.Owner == f.Player() {
				f.minefields[o.Number] = o.MinefieldType
			}
		}
	}
}

// Player returns the index (0-15) of the player giving the orders.
func (f *File) Player() int { return f.header.PlayerIndex() }

// Turn returns the turn number the orders are for (0 = year 2400).
func (f *File) Turn() int { return int(f.header.Turn) }

// Len returns the number of order blocks added so far, with the messages.
func (f *File) Len() int { return len(f.orders) + len(f.messages) }

func (f *File) add(typeID blocks.BlockTypeID, data []byte) {
	f.orders = append(f.orders, encodedBlock{typeID, data})
}

// Bytes returns the content of the order file.
func (f *File) Bytes() ([]byte, error) {
	size := 0
	for _, o := range f.orders {
		size += 2 + len(o.data)
	}
	if size > maxOrdersSize {
		return nil, fmt.Errorf("%w: too many orders (%d bytes)", ErrInvalidOrder, size)
	}
	hash := blocks.FileHashBlock{
		OrdersSize:   size,
		SerialNumber: f.registration.serial,
		HardwareHash: f.registration.hardwareHash[:],
	}

	h := &f.header
	crippled := 0
	if h.Crippled() {
		crippled = 1
	}
	w := store.NewFileWriter()
	w.InitEncryption(h.Salt(), int(h.GameID), int(h.Turn), h.PlayerIndex(), crippled)

	out := w.WriteHeader(h)
	out = append(out, w.WriteEncryptedBlock(blocks.FileHashBlockType, hash.Encode())...)
	for _, o := range slices.Concat(f.orders, f.messages) {
		out = append(out, w.WriteEncryptedBlock(o.typeID, o.data)...)
	}
	return append(out, w.WriteFooter(false, 0)...), nil
}

// inRange returns an error if value is not between low and high included.
func inRange(name string, value, low, high int) error {
	if value < low || value > high {
		return fmt.Errorf("%w: %s %d is not between %d and %d", ErrInvalidOrder, name, value, low, high)
	}
	return nil
}
