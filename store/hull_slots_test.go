package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/parser"
)

// Designs saved by the game must fit in the slots of the hull table.
func TestDesigns_FitHullSlots(t *testing.T) {
	files, err := filepath.Glob("../testdata/scenario-*/*.m[0-9]")
	require.NoError(t, err)
	hulls := map[int]bool{}
	for _, name := range files {
		raw, err := os.ReadFile(name)
		require.NoError(t, err)
		list, err := parser.FileData(raw).BlockList()
		require.NoError(t, err, name)
		for _, b := range list {
			d, ok := b.(blocks.DesignBlock)
			if !ok || !d.IsFullDesign {
				continue
			}
			hull := data.GetHull(d.HullId)
			require.NotNil(t, hull)
			hulls[hull.ID] = true
			if !assert.Len(t, d.Slots, len(hull.Slots), "%s: %s", name, d.Name) {
				continue
			}
			for i, s := range d.Slots {
				if s.Count == 0 {
					continue
				}
				assert.True(t, hull.Slots[i].Accepts(s.Category), "%s: %s slot %d", name, d.Name, i)
				assert.LessOrEqual(t, s.Count, hull.Slots[i].MaxItems, "%s: %s slot %d", name, d.Name, i)
			}
		}
	}
	assert.Greater(t, len(hulls), 8, "the samples should cover several hulls")
	t.Logf("%d hulls checked", len(hulls))
}
