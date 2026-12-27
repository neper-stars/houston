package blocks

import (
	"encoding/binary"

	"github.com/neper-stars/houston/data"
)

// Special values of TurnMessage.Goto. Any other value is the ID of a planet, or has the flags below.
const (
	MessageGotoBattleReport = -7
	MessageGotoObject       = -6 // the ID of the object is the first parameter of the message
	MessageGotoScore        = -4
	MessageGotoShipDesign   = -3
	MessageGotoResearch     = -2
	MessageGotoNone         = -1

	MessageGotoBattleFlag = 0x4000 // with the ID of the battle
	MessageGotoRelations  = 0x4800
	MessageGotoFleetFlag  = 0x8000 // with the owner (bits 9-12) and the number (bits 0-8) of the fleet
	MessageGotoPartFlag   = 0xC000 // with the bit number of the kind of part (bits 8-11) and the item (bits 0-7)
)

const (
	turnMessageHeader = 4
	messageIDBits     = 9
)

// TurnMessage is a message of the game to a player: "You have built 3 factories on Sparta."
// All of them are in the events block, in the order that the game shows them.
type TurnMessage struct {
	ID     int // index of data.TurnMessageTexts
	Goto   int // what the message is about: a planet ID, or see the MessageGoto constants
	Params []int
}

// TurnMessages decodes all the messages of the block. A message has a word with its ID (9 bits) and which of its
// parameters are words (7 bits), then what it is about, then its parameters: words, or bytes.
// It stops at the first message that is not valid.
func (eb *EventsBlock) TurnMessages() []TurnMessage {
	list := []TurnMessage{}
	raw := eb.Decrypted
	for len(raw) >= turnMessageHeader {
		header := binary.LittleEndian.Uint16(raw)
		m := TurnMessage{ID: int(header & (1<<messageIDBits - 1)), Goto: signed(raw[2:])}
		if m.ID >= len(data.TurnMessageTexts) {
			break
		}
		raw = raw[turnMessageHeader:]
		for words := header >> messageIDBits; len(m.Params) < data.TurnMessageTexts[m.ID].Params; words >>= 1 {
			switch {
			case words&1 == 1 && len(raw) >= 2:
				m.Params = append(m.Params, signed(raw))
				raw = raw[2:]
			case words&1 == 0 && len(raw) >= 1:
				m.Params = append(m.Params, int(raw[0]))
				raw = raw[1:]
			default:
				return list
			}
		}
		list = append(list, m)
	}
	return list
}

func signed(raw []byte) int {
	return int(int16(binary.LittleEndian.Uint16(raw))) //nolint:gosec // the words of the file are signed
}

// GotoPlanet returns the ID of the planet that the message is about.
func (m TurnMessage) GotoPlanet() (id int, ok bool) {
	return m.Goto, m.Goto >= 0 && m.Goto < MessageGotoBattleFlag
}

// GotoFleet returns the fleet that the message is about.
func (m TurnMessage) GotoFleet() (owner, number int, ok bool) {
	word := m.Goto & 0xFFFF
	return word >> messageIDBits & 0xF, word & (1<<messageIDBits - 1), m.Goto < MessageGotoBattleReport && word&MessageGotoPartFlag == MessageGotoFleetFlag
}

// GotoBattle returns the ID of the battle that the message is about.
func (m TurnMessage) GotoBattle() (id int, ok bool) {
	return m.Goto &^ MessageGotoBattleFlag, m.Goto >= MessageGotoBattleFlag && m.Goto != MessageGotoRelations
}

// GotoPart returns the technology that the message is about: its kind, one of data.Slot... or of the bits after them
// (0x0400 starbase hull, 0x2000 terraforming, 0x4000 ship hull, 0x8000 planetary), and its number from 0.
func (m TurnMessage) GotoPart() (kind uint16, item int, ok bool) {
	word := m.Goto & 0xFFFF
	return 1 << (word >> 8 & 0xF), word & 0xFF, m.Goto < MessageGotoBattleReport && word&MessageGotoPartFlag == MessageGotoPartFlag
}
