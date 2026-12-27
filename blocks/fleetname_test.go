package blocks_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
)

func TestPrimaryDesignSlot(t *testing.T) {
	hulls := map[int]int{2: data.HullFuelTransport, 5: data.HullSuperFuelXport}
	hull := func(slot int) int { return hulls[slot] } // the others are small freighters
	for name, test := range map[string]struct {
		counts        [16]int
		slot, designs int
	}{
		"no ship":                         {[16]int{}, -1, 0},
		"one design":                      {[16]int{7: 3}, 7, 1},
		"most numerous":                   {[16]int{0: 1, 7: 3}, 7, 2},
		"first when equal":                {[16]int{1: 3, 7: 3}, 1, 2},
		"as many fuel transports":         {[16]int{2: 3, 7: 3}, 7, 2},
		"more fuel transports":            {[16]int{2: 4, 7: 3}, 2, 2},
		"one fuel transport":              {[16]int{5: 1}, 5, 1},
		"one fuel transport, one warship": {[16]int{5: 1, 6: 1}, 6, 2},
	} {
		t.Run(name, func(t *testing.T) {
			slot, designs := blocks.PrimaryDesignSlot(test.counts, hull)
			assert.Equal(t, test.slot, slot)
			assert.Equal(t, test.designs, designs)
		})
	}
}

func TestDefaultFleetName(t *testing.T) {
	assert.Equal(t, "Scout #3", blocks.DefaultFleetName("Scout", 1, 2))
	assert.Equal(t, "Scout+ #3", blocks.DefaultFleetName("Scout", 2, 2))
	assert.Equal(t, "Fleet #3", blocks.DefaultFleetName("", 2, 2))
	assert.Equal(t, "1234567890123456789012345678+ #1", blocks.DefaultFleetName("12345678901234567890123456789012", 2, 0))
	assert.Equal(t, "12345678901234567890123456789012 #1", blocks.DefaultFleetName("12345678901234567890123456789012", 1, 0))
}
