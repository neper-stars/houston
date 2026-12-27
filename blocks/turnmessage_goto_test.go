package blocks

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/data"
)

func TestTurnMessage_GotoPart(t *testing.T) {
	kind, item, ok := TurnMessage{Goto: 0xC40A - 0x10000}.GotoPart() // as the words of the file, signed
	assert.True(t, ok)
	assert.Equal(t, data.SlotBeamWeapon, kind)
	assert.Equal(t, 10, item)
	for _, other := range []int{MessageGotoNone, MessageGotoResearch, MessageGotoBattleReport, 12, 0x4001, 0x8203 - 0x10000} {
		_, _, ok := TurnMessage{Goto: other}.GotoPart()
		assert.False(t, ok, other)
	}
}
