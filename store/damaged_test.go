package store_test

import (
	"bytes"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/parser"
	"github.com/neper-stars/houston/store"
)

// A damaged file must never stop the program that reads it.
func TestAddFile_Damaged(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // the same damages each time
	for _, name := range []string{"game.m1", "game.h1", "game.xy"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("../testdata/scenario-minefield/" + name)
			require.NoError(t, err)
			try := func(damaged []byte) {
				assert.NotPanics(t, func() {
					_, _ = parser.FileData(damaged).FileHeader()
					_, _ = parser.FileData(damaged).BlockList()
					_ = store.New().AddFile(name, damaged)
				})
			}
			for size := 0; size < len(data); size += 1 + len(data)/200 {
				try(data[:size])
			}
			for range 300 {
				damaged := bytes.Clone(data)
				damaged[random.IntN(len(damaged))] = byte(random.IntN(256))
				try(damaged)
			}
		})
	}
	require.ErrorIs(t, store.New().AddFile("game.m1", nil), store.ErrNoHeader)
	require.ErrorIs(t, store.New().AddFile("game.m1", []byte{1}), parser.ErrDamagedFile)
}
