package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/store"
)

// The original game created both files, each with a single setting.
func TestGameSettings(t *testing.T) {
	for file, setting := range map[string]int{
		"accelerated.xy": data.GameSettingAcceleratedBBS, "public-scores.xy": data.GameSettingPublicScores,
	} {
		content, err := os.ReadFile(filepath.Join("../testdata/scenario-settings", file))
		require.NoError(t, err)
		gs := store.New()
		require.NoError(t, gs.AddFile("game.xy", content))
		for one, name := range data.GameSettingNames {
			assert.Equal(t, one == setting, gs.HasGameSetting(one), "%s: %s", file, name)
		}
	}
}
