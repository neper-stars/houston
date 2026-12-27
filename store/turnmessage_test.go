package store_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/store"
)

func messages(t *testing.T, folder string, player int) (*store.GameStore, []string) {
	t.Helper()
	gs := store.New()
	for _, name := range []string{"game.xy", "game.m1"} {
		data, err := os.ReadFile("../testdata/" + folder + "/" + name)
		require.NoError(t, err)
		require.NoError(t, gs.AddFile(name, data))
	}
	texts := []string{}
	for _, e := range gs.AllEvents() {
		for _, m := range e.TurnMessages {
			texts = append(texts, gs.TurnMessageText(m, player))
		}
	}
	return gs, texts
}

// The expected texts are those of the original engine for the same turns.
func TestTurnMessages(t *testing.T) {
	_, texts := messages(t, "scenario-enemy-planets-full", 0)
	assert.Contains(t, texts, "Your recent breakthrough in Construction has also given you the Privateer hull type. "+
		"To build ships with this design, go to the Ship Design dialog, select Available Hull Types, and press Copy Selected Design.")

	_, texts = messages(t, "scenario-diplomacy/2/side1", 0)
	assert.Contains(t, texts, "Large Freighter #4 has loaded 8kT of Ironium from Salvage.")
}

func TestTurnMessageText(t *testing.T) {
	gs, _ := messages(t, "scenario-enemy-planets-full", 0)
	for name, test := range map[string]struct {
		message blocks.TurnMessage
		want    string
	}{
		"unknown player":  {blocks.TurnMessage{ID: 0xAA, Params: []int{0, 14 | 0x30}}, "You have found a planet occupied by someone else. " + gs.PlanetName(0) + " is currently owned by Player 15."},
		"small percent":   {blocks.TurnMessage{ID: 0xAC, Params: []int{725, 0}}, "You have found a new habitable planet.  Your colonists will grow by up to 7.25% per year if you colonize " + gs.PlanetName(0) + "."},
		"large percent":   {blocks.TurnMessage{ID: 0xAC, Params: []int{1500, 0}}, "You have found a new habitable planet.  Your colonists will grow by up to 15% per year if you colonize " + gs.PlanetName(0) + "."},
		"too few numbers": {blocks.TurnMessage{ID: 0x154}, "You have received 0 battle recordings this year."},
		"unused ID":       {blocks.TurnMessage{ID: 0x100}, ""},
		"no such ID":      {blocks.TurnMessage{ID: 0x1FF}, ""},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, test.want, gs.TurnMessageText(test.message, 0)) })
	}
}

func TestTurnMessageGoto(t *testing.T) {
	planet, ok := blocks.TurnMessage{Goto: 12}.GotoPlanet()
	assert.True(t, ok)
	assert.Equal(t, 12, planet)

	owner, number, ok := blocks.TurnMessage{Goto: -32766 + 3<<9}.GotoFleet()
	assert.True(t, ok)
	assert.Equal(t, []int{3, 2}, []int{owner, number})

	battle, ok := blocks.TurnMessage{Goto: 0x4002}.GotoBattle()
	assert.True(t, ok)
	assert.Equal(t, 2, battle)

	for _, other := range []int{blocks.MessageGotoNone, blocks.MessageGotoResearch, blocks.MessageGotoObject, blocks.MessageGotoRelations, -13043} {
		m := blocks.TurnMessage{Goto: other}
		_, isPlanet := m.GotoPlanet()
		_, _, isFleet := m.GotoFleet()
		_, isBattle := m.GotoBattle()
		assert.False(t, isPlanet || isFleet || isBattle, other)
	}
}

func TestTurnMessagesDamaged(t *testing.T) {
	block := blocks.EventsBlock{}
	block.Decrypted = []byte{0x35, 0, 12, 0, 12, 0x36, 0, 12, 0, 12} // the count of the second one is missing
	assert.Len(t, block.TurnMessages(), 1)
	block.Decrypted = []byte{0xFF, 0x01, 0, 0}
	assert.Empty(t, block.TurnMessages())
}
