package store

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

var (
	messageFields      = [...]string{"Energy", "Weapons", "Propulsion", "Construction", "Electronics", "Biotechnology", "<Lowest field>"}
	messageCargo       = [...]string{"Ironium", "Boranium", "Germanium", "Colonists", "Fuel", "Resources"}
	messageCargoUnits  = [...]string{"kT", "kT", "kT", "00", "mg", "% "}
	messageMinefields  = [...]string{"Standard", "Heavy", "Speed Bump"}
	messageEnvironment = [...]string{"Gravity", "Temperature", "Radiation"}
	messageObjects     = [...]string{"Mine Field", "Mineral Packet", "Wormhole", "Mystery Trader", "Salvage Field", "Mystery Object"}
	messageChanges     = [...]string{"decreased", "increased"}

	// messageParts are the kinds of parts, by the number of their bit.
	messageParts = [...]data.ItemCategory{
		data.CategoryEngine, data.CategoryScanner, data.CategoryShield, data.CategoryArmor,
		data.CategoryBeamWeapon, data.CategoryTorpedo, data.CategoryBomb, data.CategoryMiningRobo,
		data.CategoryMineLayer, data.CategoryOrbital, data.CategoryStarbase, data.CategoryElectrical,
		data.CategoryMechanical, data.CategoryTerraform, data.CategoryShipHull, data.CategoryPlanetary,
	}
)

// The forms of the name of a player in a message.
const (
	playerPlural = 0x10
	playerThe    = 0x20
	playerVerb   = 0xC0 // 0x40 "have", 0x80 "are"
	playerHave   = 0x40
	playerAre    = 0x80
	playerNumber = 0x0F
)

const (
	objectNumberBits = 9
	starbaseDesign   = 16 // the first design number of starbases
)

// TurnMessageText writes a message as the game shows it to a player (0-15).
// This is PszFormatString in the source of Stars!.
func (gs *GameStore) TurnMessageText(m blocks.TurnMessage, player int) string {
	if m.ID < 0 || m.ID >= len(data.TurnMessageTexts) {
		return ""
	}
	w := messageWriter{gs: gs, player: player, params: m.Params, cargo: -1}
	format := data.TurnMessageTexts[m.ID].Text
	for {
		before, after, found := strings.Cut(format, `\`)
		w.text.WriteString(before)
		if !found || after == "" {
			return w.text.String()
		}
		w.text.WriteString(w.param(after[0]))
		format = after[1:]
	}
}

type messageWriter struct {
	gs     *GameStore
	player int
	params []int
	cargo  int // the last one, that gives the unit of amounts
	text   strings.Builder
}

// next returns the next parameter, 0 when there are no more.
func (w *messageWriter) next() int {
	if len(w.params) == 0 {
		return 0
	}
	value := w.params[0]
	w.params = w.params[1:]
	return value
}

// long returns the next two parameters as one number.
func (w *messageWriter) long() int32 {
	low, high := w.next(), w.next()
	return int32(uint32(low&0xFFFF) | uint32(high&0xFFFF)<<16) //nolint:gosec // as in the file
}

func (w *messageWriter) param(code byte) string {
	switch code {
	case 'i':
		return fmt.Sprint(w.next())
	case 'v':
		return fmt.Sprint(w.long())
	case 'V': // the cargo comes next, and has its own code
		amount := w.long()
		if len(w.params) > 0 {
			w.cargo = w.params[0]
		}
		return fmt.Sprint(amount) + name(messageCargoUnits[:], w.cargo)
	case 'U':
		return fmt.Sprint(w.long()) + name(messageCargoUnits[:], w.cargo)
	case 'P':
		return percent(w.next())
	case 'X':
		w.next()
		return ""
	case 'm':
		w.cargo = w.next()
		return name(messageCargo[:], w.cargo)
	case 'M':
		return name(messageMinefields[:], w.next())
	case 'G':
		return name(messageObjects[:], w.next())
	case 'I':
		return name(messageChanges[:], w.next())
	case 'j':
		return name(messageFields[:], w.next())
	case 'e':
		return name(messageEnvironment[:], w.next())
	case 'E':
		value := w.next()
		return environmentText(value>>8&0xFF, value&0xFF)
	case 'k':
		kind, item := w.next()&0xFFFF, w.next()&0xFF
		return partText(kind, item)
	default:
		return w.nameParam(code)
	}
}

// nameParam writes the names of what is in the game.
func (w *messageWriter) nameParam(code byte) string {
	switch code {
	case 'p':
		return w.planet(w.next())
	case 's':
		return w.fleet(w.next())
	case 'o':
		return w.planetOrFleet(w.next())
	case 'n':
		return w.place(w.next(), w.next())
	case 'g':
		return w.object(w.next())
	case 'F':
		return w.formerFleet(w.next())
	case 'z':
		return w.design(w.next())
	case 'l', 'L':
		value := w.next()
		return w.gs.playerNameIn(value&playerNumber, code == 'L', value&playerPlural != 0, value&playerThe != 0, value&playerVerb)
	case 'O':
		return w.race(w.next() >> objectNumberBits & playerNumber)
	case 'S':
		if owner := w.next(); owner != w.player {
			return " of " + w.race(owner) + " origin"
		}
		return ""
	case 'Z':
		return w.players(w.next() & 0xFFFF)
	default:
		return string(code)
	}
}

func name(names []string, index int) string {
	if index < 0 || index >= len(names) {
		return ""
	}
	return names[index]
}

// percent writes hundredths of percents, with two digits below 10%.
func percent(value int) string {
	if value/100 >= 10 {
		return fmt.Sprintf("%d%%", value/100)
	}
	return fmt.Sprintf("%d.%d%%", value/100, value%100)
}

// partText names a part: kind has the bit of a category, and items are numbered from 0.
func partText(kind, item int) string {
	if kind == 0 {
		return ""
	}
	switch category := messageParts[bits.TrailingZeros(uint(kind))]; category { //nolint:gosec // never negative
	case data.CategoryShipHull, data.CategoryStarbase:
		if category == data.CategoryStarbase && !data.IsStarbaseHull(item) {
			item += data.HullOrbitalFort
		}
		if hull := data.GetHull(item); hull != nil {
			return hull.Name
		}
		return ""
	case data.CategoryTerraform:
		return strings.Replace(data.GetItemName(category, item+1), "+", "±", 1) // the name in the game
	default:
		return data.GetItemName(category, item+1)
	}
}

func environmentText(kind, value int) string {
	switch kind {
	case 1:
		return fmt.Sprintf("%d°C", value*4-200)
	case 2:
		return fmt.Sprintf("%dmR", value)
	default:
		return blocks.GravityDisplayString(value)
	}
}

func (w *messageWriter) planet(id int) string {
	name := w.gs.PlanetName(id & 0x7FFF)
	if id&0x8000 != 0 {
		return "Orbiting " + name
	}
	return name
}

func (w *messageWriter) planetOrFleet(id int) string {
	if id&blocks.MessageGotoFleetFlag != 0 {
		return w.fleet(id)
	}
	return w.planet(id)
}

// place is a location, or an object or a planet or a fleet with a special first number.
func (w *messageWriter) place(x, y int) string {
	switch x {
	case -2:
		return w.object(y)
	case -1:
		return w.planetOrFleet(y)
	default:
		return fmt.Sprintf("Space (%d, %d)", x, y)
	}
}

// race is the name of a player in the singular.
func (w *messageWriter) race(player int) string {
	return w.gs.playerNameIn(player, false, false, false, 0)
}

// of is before the name of what others have.
func (w *messageWriter) of(owner int) string {
	if owner == w.player {
		return ""
	}
	return w.race(owner) + " "
}

func (w *messageWriter) fleet(id int) string {
	owner, number := id>>objectNumberBits&0xF, id&(1<<objectNumberBits-1)
	if f, ok := w.gs.Fleet(owner, number); ok {
		return w.of(owner) + f.Name()
	}
	return w.of(owner) + blocks.DefaultFleetName("", 0, number)
}

// formerFleet names a fleet of the player that is gone: the message has its main design.
func (w *messageWriter) formerFleet(word int) string {
	designs, name := 1, ""
	if word&0x2000 != 0 {
		designs = 2
	}
	if d, ok := w.gs.Design(w.player, word>>objectNumberBits&0xF); ok {
		name = d.Name
	}
	return blocks.DefaultFleetName(name, designs, word&(1<<objectNumberBits-1))
}

func (w *messageWriter) design(id int) string {
	owner, number := id>>5, id&0x1F
	find := w.gs.Design
	if number >= starbaseDesign {
		find, number = w.gs.StarbaseDesign, number-starbaseDesign
	}
	name := ""
	if d, ok := find(owner, number); ok {
		name = d.Name
	}
	if owner == w.player {
		return name
	}
	return w.gs.playerNameIn(owner, false, false, true, 0) + " " + name
}

// object is PszGetThingName in the source of Stars!.
func (w *messageWriter) object(id int) string {
	number, owner, kind := id&(1<<objectNumberBits-1), id>>objectNumberBits&0xF, id>>(objectNumberBits+4)&0x7
	o, ok := w.gs.Object(kind, owner, number)
	if !ok {
		return ""
	}
	switch {
	case o.IsMinefield():
		return w.of(o.Owner) + name(messageMinefields[:], o.MinefieldType) + " Mine Field"
	case o.IsPacket():
		return w.of(o.Owner) + "Mineral Packet"
	case o.IsSalvage:
		return "Salvage"
	case o.IsWormhole():
		return "Wormhole"
	case o.IsTrader():
		return "Mystery Trader"
	default:
		return "Mystery Object"
	}
}

// players lists the players of a mask: "the Humanoids, the Rabbitoids and the Insectoids".
func (w *messageWriter) players(mask int) string {
	names := []string{}
	for player := range 16 {
		if mask>>player&1 == 1 {
			names = append(names, w.gs.playerNameIn(player, false, true, true, 0))
		}
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// playerNameIn is PszPlayerName in the source of Stars!: the name of a player in a sentence.
func (gs *GameStore) playerNameIn(player int, capital, plural, the bool, verb int) string {
	p, ok := gs.Player(player)
	if !ok || p.NameSingular == "" {
		text := fmt.Sprintf("Player %d", player+1)
		if !plural {
			text += "'s"
		}
		return text + map[int]string{playerHave: " has", playerAre: " is"}[verb]
	}
	text := p.NameSingular
	if plural && p.NamePlural != "" {
		text = p.NamePlural
	}
	if the {
		text = "the " + text
		if capital {
			text = "T" + text[1:]
		}
	}
	text = strings.TrimRight(text, " ")
	if text == "" {
		text = "No Name"
	}
	if plural && p.NamePlural == "" && !strings.HasSuffix(text, "s") && !strings.HasSuffix(text, "se") {
		text += "s"
	}
	return text + map[int]string{playerHave: " have", playerAre: " are"}[verb]
}
