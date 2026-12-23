package store_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/store"
)

// The turns of the test games hold the resources that the game computed itself.
func TestResources_MatchTheGame(t *testing.T) {
	turnFile := regexp.MustCompile(`(?i)\.m(\d+)$`)
	compared, different := 0, 0
	err := filepath.WalkDir("../testdata", func(path string, d fs.DirEntry, err error) error {
		m := turnFile.FindStringSubmatch(path)
		if err != nil || d.IsDir() || m == nil {
			return err
		}
		number, err := strconv.Atoi(m[1])
		if err != nil {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		gs := store.New()
		if gs.AddFile("game.m"+m[1], content) != nil {
			return nil // files that need a password
		}
		player, ok := gs.Player(number - 1)
		stored := gs.PlayerScore(number - 1)
		if !ok || !player.HasFullData || stored == nil || player.PRT == blocks.PRTAlternateReality {
			return nil
		}
		total := 0
		for _, p := range gs.PlanetsByOwner(number - 1) {
			total += gs.CResourcesAtPlanet(p, player)
		}
		compared++
		if int64(total) != stored.Resources {
			different++
			t.Errorf("%s: %d resources instead of %d", path, total, stored.Resources)
		}
		return nil
	})
	require.NoError(t, err)
	require.Greater(t, compared, 150)
	t.Logf("%d of %d turns are different", different, compared)
}
