package store_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/data"
	"github.com/neper-stars/houston/store"
)

// The game needs two of: technology 8 in 2 fields, 20% of the planets, 20% more score than the
// second player. It was won in 2440: in 2453 the file has the scores of the three players.
func TestStoredScore_Victory(t *testing.T) {
	gs := store.New()
	for _, name := range []string{"game.xy", "game.m1"} {
		content, err := os.ReadFile("../testdata/scenario-victory/" + name)
		require.NoError(t, err)
		require.NoError(t, gs.AddFile(name, content))
	}
	for player, want := range []struct {
		conditions data.VictoryCondition
		winner     bool
		rank       int
	}{
		// 6 10 6 6 6 5 is only one level of 8.
		{data.VictoryOwnsPercentPlanets | data.VictoryExceedSecondPlace | data.VictoryHighestScoreYears, true, 1},
		{data.VictoryOwnsPercentPlanets | data.VictoryAttainsPercentTechLevels, true, 2},
		{data.VictoryAttainsPercentTechLevels, false, 3},
	} {
		s := gs.PlayerScore(player)
		require.NotNil(t, s)
		require.Equal(t, want.conditions, s.ConditionsMet, "player %d", player+1)
		require.Equal(t, want.winner, s.Winner)
		require.Equal(t, want.rank, s.Rank)
		require.Equal(t, 53, s.Turn)
	}
}

func TestPlayerScoresBlock_Encode(t *testing.T) {
	for _, file := range []string{"scenario-victory/game.m1", "scenario-history/game.h2"} {
		content, err := os.ReadFile("../testdata/" + file)
		require.NoError(t, err)
		gs := store.New()
		require.NoError(t, gs.AddFile(file, content))
		found := 0
		for _, source := range gs.Sources() {
			for _, b := range source.Blocks {
				if s, ok := b.(blocks.PlayerScoresBlock); ok {
					found++
					require.Equal(t, []byte(s.Decrypted), s.Encode(), file)
				}
			}
		}
		require.Positive(t, found)
	}
}

// The score of this year wins over those of the history file, in any order.
func TestStoredScore_HistoryAndTurn(t *testing.T) {
	for _, names := range [][]string{{"game.m2", "game.h2"}, {"game.h2", "game.m2"}} {
		gs := store.New()
		for _, name := range names {
			content, err := os.ReadFile("../testdata/scenario-history/" + name)
			require.NoError(t, err)
			require.NoError(t, gs.AddFile(name, content))
		}
		s := gs.PlayerScore(1)
		require.NotNil(t, s)
		require.Equal(t, 29, s.Score, names)
		require.Equal(t, 8, s.Turn, names)
		require.Positive(t, s.Rank, names)
	}
}
