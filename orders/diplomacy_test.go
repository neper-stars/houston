package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
)

func TestRelations_Invalid(t *testing.T) {
	f := startOrders(t)
	assert.ErrorIs(t, f.Relations(nil), orders.ErrInvalidOrder)
	assert.ErrorIs(t, f.Relations([]int{0, 3}), orders.ErrInvalidOrder)
	assert.Zero(t, f.Len(), "refused orders must not be written")
}

func TestEngine_Relations(t *testing.T) {
	g := newGame(t)
	for _, relation := range []int{blocks.RelationFriend, blocks.RelationEnemy} {
		gs := g.playTurn(t, func(f *orders.File) {
			require.NoError(t, f.Relations([]int{relation, relation}))
		})
		player, ok := gs.Player(me)
		require.True(t, ok)
		assert.Equal(t, relation, player.GetRelationTo(1))
		assert.Equal(t, blocks.RelationNeutral, player.GetRelationTo(me))
	}
}
