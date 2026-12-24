package parser_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// firstBattle returns the first battle of a turn file.
func firstBattle(t *testing.T, file string) blocks.BattleBlock {
	t.Helper()
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	list, err := parser.FileData(data).BlockList()
	require.NoError(t, err)
	for _, block := range list {
		if bb, ok := block.(blocks.BattleBlock); ok {
			return bb
		}
	}
	require.Fail(t, "no battle in "+file)
	return blocks.BattleBlock{}
}

// The expected values were read on the screenshots of the Battle VCR next to the turn files. The
// VCR counts the rounds from 1, the file from 0.
func TestBattlePositions(t *testing.T) {
	const dir = "../testdata/scenario-message/event/battle/"
	tests := []struct {
		name   string
		file   string
		phases int // shown by the VCR, with the setup phase
		want   []blocks.BattlePhase
	}{
		{"battle 1", dir + "side1/game.m1", 68, []blocks.BattlePhase{
			{PhaseNum: 5, Round: 0, StackID: 5, GridX: 7, GridY: 6, TargetID: -1},
			{PhaseNum: 23, Round: 2, StackID: 4, GridX: 4, GridY: 6, Fired: true, TargetID: 0, Killed: 1},
			{PhaseNum: 30, Round: 3, StackID: 5, GridX: 7, GridY: 6, Fired: true, TargetID: 4},
			{PhaseNum: 47, Round: 7, StackID: 3, GridX: -1, GridY: -1, Left: true, TargetID: -1},
		}},
		{"battle 2", dir + "battle-02/side1/game.m1", 61, []blocks.BattlePhase{
			{PhaseNum: 35, Round: 5, StackID: 0, GridX: 6, GridY: 4, Fired: true, TargetID: 1},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bb := firstBattle(t, tt.file)

			// Two players begin at (1, 4) and (8, 5)
			for i, stack := range bb.Stacks {
				x, y := stack.Grid()
				if stack.OwnerPlayerID == 0 {
					assert.Equal(t, [2]int{1, 4}, [2]int{x, y}, "stack %d", i)
				} else {
					assert.Equal(t, [2]int{8, 5}, [2]int{x, y}, "stack %d", i)
				}
			}

			phases := bb.Phases()
			require.Len(t, phases, tt.phases-1, "all phases but the setup")
			for _, want := range tt.want {
				assert.Equal(t, want, phases[want.PhaseNum-2])
			}

			// Stacks stay on the grid until they leave
			for _, phase := range phases {
				if !phase.Left {
					assert.True(t, phase.GridX >= 0 && phase.GridY >= 0, "%s", phase)
				}
			}
		})
	}
}
