package orders

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../testdata", name))
	require.NoError(t, err)
	return b
}

// withPlans returns an order file creating these battle plans, without the checks
// of SetBattlePlan.
func withPlans(t *testing.T, mFile []byte, ids ...int) []byte {
	t.Helper()
	f, err := New(mFile, Registration{})
	require.NoError(t, err)
	for _, id := range ids {
		b := blocks.BattlePlanBlock{PlanId: id, Name: "New"}
		f.add(blocks.BattlePlanBlockType, b.Encode())
	}
	x, err := f.Bytes()
	require.NoError(t, err)
	return x
}

// The expected results are those of the real host.
func TestCheck_BattlePlanNumbers(t *testing.T) {
	m := read(t, "scenario-engine/game.m1") // has plans 0 to 4
	for _, ids := range [][]int{{}, {5}, {4}, {5, 6, 7}, {0, 5, 5, 6}} {
		assert.NoError(t, Check(withPlans(t, m, ids...), m), "%v", ids)
	}
	for _, ids := range [][]int{{6}, {7}, {15}, {6, 5}, {5, 7, 6}} {
		assert.ErrorIs(t, Check(withPlans(t, m, ids...), m), ErrInvalidOrder, "%v", ids)
	}
}

func TestCheck_DeletedBattlePlans(t *testing.T) {
	m := read(t, "scenario-engine/game.m1") // has plans 0 to 4
	after := func(deleted, created int) error {
		f, err := New(m, Registration{})
		require.NoError(t, err)
		for _, b := range []blocks.BattlePlanBlock{{PlanId: deleted, Deleted: true}, {PlanId: created, Name: "New"}} {
			f.add(blocks.BattlePlanBlockType, b.Encode())
		}
		x, err := f.Bytes()
		require.NoError(t, err)
		return Check(x, m)
	}
	assert.NoError(t, after(2, 4))
	assert.NoError(t, after(9, 5), "nothing to delete")
	assert.ErrorIs(t, after(2, 5), ErrInvalidOrder)
	assert.ErrorIs(t, after(0, 4), ErrInvalidOrder, "the default plan")
}

func TestCheck_AcceptsClientFiles(t *testing.T) {
	xFile := regexp.MustCompile(`(?i)\.x(\d+)$`)
	checked := 0
	err := filepath.WalkDir("../testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !xFile.MatchString(path) {
			return err
		}
		x, err := os.ReadFile(path)
		require.NoError(t, err)
		m, err := os.ReadFile(xFile.ReplaceAllString(path, ".m$1"))
		if err != nil {
			return nil //nolint:nilerr // this order file has no turn file
		}
		checked++
		assert.NoError(t, Check(x, m), path)
		return nil
	})
	require.NoError(t, err)
	t.Logf("%d files checked", checked)
	assert.Greater(t, checked, 50)
}

func TestCheck_UnreadableFiles(t *testing.T) {
	m := read(t, "scenario-engine/game.m1")
	assert.ErrorIs(t, Check(nil, m), ErrInvalidOrder)
	assert.ErrorIs(t, Check([]byte("not a Stars! file"), m), ErrInvalidOrder)
	assert.ErrorIs(t, Check(m, m), ErrInvalidOrder)
	assert.Error(t, Check(withPlans(t, m), nil), "without turn file")

	// Uploaded files can hold anything: damaged ones must not crash the caller.
	x := withPlans(t, m, 5, 6)
	for i := range x {
		assert.NotPanics(t, func() { _ = Check(x[:i], m) }, "cut at %d", i)
		damaged := append([]byte(nil), x...)
		damaged[i] ^= 0xFF
		assert.NotPanics(t, func() { _ = Check(damaged, m) }, "damaged at %d", i)
	}
}
