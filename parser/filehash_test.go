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

// TestFileHashBlock_AllOrderFiles checks the layout of block 9 on every order
// file written by a real client: the size matches the orders, the serial is
// valid, and encoding gives back the same bytes.
func TestFileHashBlock_AllOrderFiles(t *testing.T) {
	xFile := regexp.MustCompile(`\.x\d+$`)
	checked := 0
	err := filepath.WalkDir("../testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !xFile.MatchString(strings.ToLower(path)) {
			return err
		}
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		blockList, err := parser.FileData(data).BlockList()
		require.NoError(t, err, path)

		var hash *blocks.FileHashBlock
		size := 0
		for _, b := range blockList {
			switch v := b.(type) {
			case blocks.FileHashBlock:
				hash = &v
			case blocks.FileHeader, blocks.FileFooterBlock, blocks.MessageBlock:
			default:
				size += 2 + len(b.BlockData())
			}
		}
		if hash == nil {
			return nil
		}
		checked++
		assert.Equal(t, size, hash.OrdersSize, path)
		assert.Contains(t, []uint32{2, 4, 6, 18, 22}, hash.SerialNumber/(36*36*36*36), path)
		assert.Equal(t, []byte(hash.DecryptedData()), hash.Encode(), path)
		return nil
	})
	require.NoError(t, err)
	assert.Greater(t, checked, 70)
}
