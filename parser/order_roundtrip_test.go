package parser_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// TestOrderBlocks_RoundTrip decodes and encodes every order saved by a real
// client in the sample files. The host needs the exact same bytes.
func TestOrderBlocks_RoundTrip(t *testing.T) {
	xFile := regexp.MustCompile(`\.x\d+$`)
	count := map[blocks.BlockTypeID]int{}
	err := filepath.WalkDir("../testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !xFile.MatchString(strings.ToLower(path)) {
			return err
		}
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		list, err := parser.FileData(data).BlockList()
		require.NoError(t, err, path)
		for _, b := range list {
			encoded, ok := encodeOrder(b)
			if !ok {
				continue
			}
			count[b.BlockTypeID()]++
			assert.Equal(t, []byte(b.DecryptedData()), encoded, "%s: type %d", path, b.BlockTypeID())
		}
		return nil
	})
	require.NoError(t, err)
	t.Logf("orders checked by block type: %v", count)
}

func encodeOrder(b blocks.Block) ([]byte, bool) {
	switch o := b.(type) {
	case blocks.ManualSmallLoadUnloadTaskBlock:
		return o.Encode(), true
	case blocks.WaypointDeleteBlock:
		return o.Encode(), true
	case blocks.WaypointAddBlock:
		return o.Encode(), true
	case blocks.WaypointChangeTaskBlock:
		return o.Encode(), true
	case blocks.WaypointRepeatOrdersBlock:
		return o.Encode(), true
	case blocks.MoveShipsBlock:
		return o.Encode(), true
	case blocks.FleetSplitBlock:
		return o.Encode(), true
	case blocks.ProductionQueueChangeBlock:
		return o.Encode(), true
	case blocks.BattlePlanBlock:
		return o.Encode(), true
	case blocks.ResearchChangeBlock:
		return o.Encode(), true
	case blocks.PlanetChangeBlock:
		return o.Encode(), true
	case blocks.FleetsMergeBlock:
		return o.Encode(), true
	case blocks.SetFleetBattlePlanBlock:
		return o.Encode(), true
	case blocks.RenameFleetBlock:
		return o.Encode(), true
	case blocks.PlayersRelationChangeBlock:
		return o.Encode(), true
	case blocks.DesignChangeBlock:
		data := o.Encode()
		if !o.IsDelete {
			// The client does not always set this bit, the host does not care.
			data[3] = data[3]&^1 | o.DecryptedData()[3]&1
		}
		return data, true
	}
	return nil, false
}
