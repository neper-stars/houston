package parser_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// TestScenarioBattleContinuation reads a turn with a battle too large for one
// block: its stack array itself continues in the Type 39 blocks that follow.
// This used to panic.
func TestScenarioBattleContinuation(t *testing.T) {
	data, err := os.ReadFile("../testdata/scenario-battle-continuation/game.m6")
	require.NoError(t, err)

	blockList, err := parser.FileData(data).BlockList()
	require.NoError(t, err)

	var battles []blocks.BattleBlock
	continuations := 0
	for _, b := range blockList {
		switch v := b.(type) {
		case blocks.BattleBlock:
			battles = append(battles, v)
		case blocks.BattleContinuationBlock:
			continuations++
		}
	}
	require.NotEmpty(t, battles)
	require.Positive(t, continuations)

	largest := 0
	for _, bb := range battles {
		largest = max(largest, bb.TotalStacks)
		assert.Len(t, bb.Stacks, bb.TotalStacks, "all stacks should be decoded")
		// header + stacks + actions must account for every byte the game declared
		assert.Equal(t, bb.RecordedSize, 14+29*len(bb.Stacks)+len(bb.RawActionData()))
	}
	assert.Equal(t, 43, largest, "the largest battle spans several blocks")
}
