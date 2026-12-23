package parser_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// TestPlayerBlock_ResearchFields compares the research settings of a turn file
// with what the client displays for it: testdata/scenario-research-next-change/
// research-before.png shows Biotechnology, then <Same field>, at 15%.
func TestPlayerBlock_ResearchFields(t *testing.T) {
	data, err := os.ReadFile("../testdata/scenario-research-next-change/game.m1")
	require.NoError(t, err)
	blockList, err := parser.FileData(data).BlockList()
	require.NoError(t, err)

	found := false
	for _, b := range blockList {
		p, ok := b.(blocks.PlayerBlock)
		if !ok || !p.FullDataFlag {
			continue
		}
		found = true
		assert.Equal(t, 15, p.ResearchPercentage)
		assert.Equal(t, "Biotechnology", blocks.ResearchFieldName(p.CurrentResearchField))
		assert.Equal(t, "<Same Field>", blocks.ResearchFieldName(p.NextResearchField))
	}
	assert.True(t, found)
}
