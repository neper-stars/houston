package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/store"
)

func TestBattlePlans_Invalid(t *testing.T) {
	f := startOrders(t) // has plans 0 to 4
	for name, err := range map[string]error{
		"tactic":          f.SetBattlePlan(4, orders.BattlePlan{Name: "x", Tactic: blocks.TacticMaximizeDamage + 1}),
		"no name":         f.SetBattlePlan(4, orders.BattlePlan{}),
		"skipped number":  f.SetBattlePlan(6, orders.BattlePlan{Name: "x"}),
		"friendly fire":   f.SetBattlePlan(0, orders.BattlePlan{Name: "x", AttackWho: blocks.AttackPlayerBase + 1}),
		"plan of a fleet": f.UseBattlePlan(scout, 5),
		"fleet":           f.UseBattlePlan(-1, 0),
	} {
		assert.ErrorIs(t, err, orders.ErrInvalidOrder, name)
	}
	assert.Zero(t, f.Len(), "refused orders must not be written")

	for id := 5; id <= 15; id++ {
		require.NoError(t, f.SetBattlePlan(id, orders.BattlePlan{Name: "x"}))
		require.NoError(t, f.UseBattlePlan(scout, id))
	}
	assert.ErrorIs(t, f.SetBattlePlan(16, orders.BattlePlan{Name: "x"}), orders.ErrInvalidOrder)
}

func TestDeleteBattlePlan(t *testing.T) {
	f := startOrders(t) // has plans 0 to 4
	assert.ErrorIs(t, f.DeleteBattlePlan(0), orders.ErrInvalidOrder, "the default plan")
	assert.ErrorIs(t, f.DeleteBattlePlan(5), orders.ErrInvalidOrder)
	require.NoError(t, f.DeleteBattlePlan(2))
	assert.ErrorIs(t, f.UseBattlePlan(scout, 4), orders.ErrInvalidOrder, "one less")
	require.NoError(t, f.SetBattlePlan(4, orders.BattlePlan{Name: "x"}))
	require.NoError(t, f.UseBattlePlan(scout, 4))
}

func TestForRepairedHost(t *testing.T) {
	f := startOrders(t)
	f.ForRepairedHost()
	require.NoError(t, f.SetBattlePlan(0, orders.BattlePlan{Name: "Default", AttackWho: blocks.AttackPlayerBase + 1}))
}

func TestEngine_DeleteBattlePlan(t *testing.T) {
	g := newGame(t)
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.UseBattlePlan(destroyer, 2))
		require.NoError(t, f.UseBattlePlan(scout, 4))
		require.NoError(t, f.DeleteBattlePlan(2))
	})
	require.Len(t, gs.BattlePlansByOwner(me), 4)
	assert.Equal(t, "Kill Starbase", planOf(t, gs, destroyer).Name)
	assert.Equal(t, "Chicken", planOf(t, gs, scout).Name)
	assert.Equal(t, "Default", planOf(t, gs, freighter).Name)
}

func TestEngine_BattlePlans(t *testing.T) {
	g := newGame(t)
	raid := orders.BattlePlan{
		Name: "Raid", Tactic: blocks.TacticDisengageIfChallenged, DumpCargo: true,
		PrimaryTarget: blocks.TargetFreighters, SecondaryTarget: blocks.TargetUnarmedShips, AttackWho: blocks.AttackPlayerBase + 1,
	}
	hide := orders.BattlePlan{Name: "Hide", Tactic: blocks.TacticDisengage, AttackWho: blocks.AttackNobody}
	gs := g.playTurn(t, func(f *orders.File) {
		require.NoError(t, f.SetBattlePlan(5, raid))
		require.NoError(t, f.SetBattlePlan(4, hide))
		require.NoError(t, f.UseBattlePlan(destroyer, 5))
		require.NoError(t, f.UseBattlePlan(scout, 4))
	})
	require.Len(t, gs.BattlePlansByOwner(me), 6)
	assert.Equal(t, raid, planOf(t, gs, destroyer))
	assert.Equal(t, hide, planOf(t, gs, scout))
	assert.Equal(t, "Default", planOf(t, gs, freighter).Name)
}

// planOf returns the battle plan used by a fleet of the player.
func planOf(t *testing.T, gs *store.GameStore, fleetNumber int) orders.BattlePlan {
	t.Helper()
	fleet, ok := gs.Fleet(me, fleetNumber)
	require.True(t, ok)
	plan, ok := gs.BattlePlan(me, fleet.BattlePlan)
	require.True(t, ok)
	return orders.BattlePlan{
		Name: plan.Name, Tactic: plan.Tactic, DumpCargo: plan.DumpCargo,
		PrimaryTarget: plan.PrimaryTarget, SecondaryTarget: plan.SecondaryTarget, AttackWho: plan.AttackWho,
	}
}
