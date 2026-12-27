package blocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlayerScoresBlock_LargeNumbers(t *testing.T) {
	score := PlayerScoresBlock{
		PlayerID: 3, Rank: 1, Score: 70000, Resources: 300000, Planets: 500, Starbases: 90,
		UnarmedShips: 8191, EscortShips: 8192, CapitalShips: 100003, TechLevels: 156,
	}
	raw := score.Encode()
	assert.Equal(t, []byte{0x70, 0x11, 0x01, 0x00}, raw[4:8], "32 bits")
	assert.Equal(t, []byte{0xFF, 0x1F, 0x00, 0x28, 0x6A, 0x58}, raw[16:22], "13 bits and a scale")

	read := NewPlayerScoresBlock(GenericBlock{Decrypted: raw})
	assert.Equal(t, 70000, read.Score)
	assert.Equal(t, 8191, read.UnarmedShips)
	assert.Equal(t, 8192, read.EscortShips)
	assert.Equal(t, 100000, read.CapitalShips, "the last digits are lost")
}
