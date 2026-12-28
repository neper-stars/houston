package orders_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/parser"
)

func startOrders(t *testing.T) *orders.File {
	t.Helper()
	return startOrdersOf(t, me)
}

func startOrdersOf(t *testing.T, player int) *orders.File {
	t.Helper()
	m, err := os.ReadFile(filepath.Join(gameDir, fmt.Sprintf("game.m%d", player+1)))
	require.NoError(t, err)
	return newOrders(t, m)
}

// written returns the blocks of the finished order file, without the file
// header, block 9 and the footer.
func written(t *testing.T, f *orders.File) []blocks.Block {
	t.Helper()
	data, err := f.Bytes()
	require.NoError(t, err)
	list, err := parser.FileData(data).BlockList()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(list), 3)
	return list[2 : len(list)-1]
}

func TestFile_Structure(t *testing.T) {
	f := startOrders(t)
	require.NoError(t, f.Research(50, orders.Energy, orders.SameField))
	require.NoError(t, f.Production(homeworld, nil))
	data, err := f.Bytes()
	require.NoError(t, err)
	list, err := parser.FileData(data).BlockList()
	require.NoError(t, err)
	require.Len(t, list, 5)

	h, ok := list[0].(blocks.FileHeader)
	require.True(t, ok)
	assert.Equal(t, uint8(blocks.FileTypeX), h.FileType)
	assert.True(t, h.TurnSubmitted())
	assert.Equal(t, f.Turn(), int(h.Turn))
	assert.Equal(t, me, h.PlayerIndex())

	hash, ok := list[1].(blocks.FileHashBlock)
	require.True(t, ok)
	assert.Equal(t, 2+2+2+2, hash.OrdersSize)
	assert.Equal(t, blocks.FileFooterBlockType, list[4].BlockTypeID())
}

func TestNew_RefusesOtherFiles(t *testing.T) {
	xy, err := os.ReadFile(filepath.Join(gameDir, "game.xy"))
	require.NoError(t, err)
	_, err = orders.New(xy, orders.Registration{})
	require.ErrorIs(t, err, orders.ErrNotTurnFile)
	_, err = orders.RegistrationFromOrderFile(xy)
	require.ErrorIs(t, err, orders.ErrNoRegistration)
}

func TestFile_InvalidOrders(t *testing.T) {
	f := startOrders(t)
	item := blocks.QueueItem{ItemId: blocks.ProductionItemMine, Count: 1021, ItemType: blocks.ProductionItemTypeStandard}
	for name, err := range map[string]error{
		"percentage": f.Research(101, orders.Energy, orders.Energy),
		"field":      f.Research(10, orders.SameField, orders.Energy),
		"quantity":   f.Production(homeworld, []blocks.QueueItem{item}),
		"planet":     f.Production(-1, nil),
	} {
		assert.ErrorIs(t, err, orders.ErrInvalidOrder, name)
	}
	assert.Zero(t, f.Len(), "refused orders must not be written")
}

// TestFile_SameAsClient gives the orders found in the files saved by the real
// client again, and checks that the same bytes are written.
func TestFile_SameAsClient(t *testing.T) {
	xFile := regexp.MustCompile(`\.x\d+$`)
	compared := map[blocks.BlockTypeID]int{}
	err := filepath.WalkDir("../testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !xFile.MatchString(strings.ToLower(path)) {
			return err
		}
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		list, err := parser.FileData(data).BlockList()
		require.NoError(t, err, path)
		h, ok := list[0].(blocks.FileHeader)
		require.True(t, ok, path)
		if h.PlayerIndex() > 1 {
			return nil // the test game only has two players
		}
		for _, b := range list {
			f := startOrdersOf(t, h.PlayerIndex())
			known, err := giveAgain(f, b)
			if !known {
				continue
			}
			require.NoError(t, err, path)
			got := written(t, f)
			require.Len(t, got, 1, path)
			assert.Equal(t, b.BlockTypeID(), got[0].BlockTypeID(), path)
			want := b.DecryptedData()
			if b.BlockTypeID() == blocks.MessageBlockType {
				want = append(make([]byte, 4), want[4:]...) // an address in the memory of the client
			}
			assert.EqualValues(t, want, got[0].DecryptedData(), "%s type %d", path, b.BlockTypeID())
			compared[b.BlockTypeID()]++
		}
		return nil
	})
	require.NoError(t, err)
	t.Logf("orders compared by block type: %v", compared)
	assert.NotEmpty(t, compared)
}

// giveAgain adds the order contained in b to f. It returns false if b is not
// an order this package writes.
func giveAgain(f *orders.File, b blocks.Block) (bool, error) {
	switch o := b.(type) {
	case blocks.ResearchChangeBlock:
		return true, f.Research(o.BudgetPercent, o.CurrentField, o.NextField)
	case blocks.ProductionQueueChangeBlock:
		return true, f.Production(o.PlanetId, o.Items)
	case blocks.PlanetChangeBlock:
		return true, f.Settings(o.PlanetId, orders.PlanetSettings{
			LeftoverToResearch: o.ContributeLeftover, RouteTo: o.RouteDestinationId,
			PacketTo: o.PacketDestinationId, PacketWarp: o.PacketWarpSpeed,
		})
	case blocks.PlayersRelationChangeBlock:
		return true, f.Relations(o.Relations)
	case blocks.MessageBlock:
		return true, f.SendMessage(o.ReceiverId-1, o.InReplyTo, o.Message)
	case blocks.SetFleetBattlePlanBlock:
		return true, f.UseBattlePlan(o.FleetNumber, o.BattlePlanIndex)
	case blocks.WaypointAddBlock:
		return true, f.AddWaypoint(o.FleetNumber, o.WaypointIndex, targetOf(o.WaypointChangeTaskBlock), o.Warp, taskOf(o.WaypointChangeTaskBlock))
	case blocks.WaypointChangeTaskBlock:
		return true, f.ChangeWaypoint(o.FleetNumber, o.WaypointIndex, targetOf(o), o.Warp, taskOf(o))
	case blocks.WaypointDeleteBlock:
		return true, f.DeleteWaypoint(o.FleetNumber, o.WaypointNumber)
	case blocks.WaypointRepeatOrdersBlock:
		return true, f.RepeatOrders(o.FleetNumber, o.EnableRepeat)
	case blocks.MoveShipsBlock:
		ships := map[int]int{}
		for _, s := range o.ShipTransfers {
			ships[s.DesignSlot] = s.Count
		}
		return true, f.MoveShips(o.DestFleetNumber&0x1FF, o.SourceFleetNumber&0x1FF, ships)
	case blocks.RenameFleetBlock:
		return true, f.RenameFleet(o.FleetNumber&0x1FF, o.NewName)
	case blocks.ManualSmallLoadUnloadTaskBlock:
		with := orders.AtPlanet(o.TargetNumber, 0, 0)
		if o.TargetType() == blocks.WaypointTargetFleet {
			with = orders.AtFleet(o.TargetNumber>>9, o.TargetNumber&0x1FF, 0, 0)
		}
		return true, f.TransferCargo(o.FleetNumber&0x1FF, with, orders.Cargo{
			Ironium: o.Ironium, Boranium: o.Boranium, Germanium: o.Germanium, Colonists: o.Colonists, Fuel: o.Fuel,
		})
	}
	return false, nil
}

func targetOf(o blocks.WaypointChangeTaskBlock) orders.Target {
	switch o.TargetType {
	case blocks.WaypointTargetPlanet:
		return orders.AtPlanet(o.Target, o.X, o.Y)
	case blocks.WaypointTargetFleet:
		return orders.AtFleet(o.TargetOwner, o.Target, o.X, o.Y)
	case blocks.WaypointTargetDeepSpace:
		return orders.AtPoint(o.X, o.Y)
	default:
		return orders.AtObject(o.Target, o.X, o.Y)
	}
}

func taskOf(o blocks.WaypointChangeTaskBlock) orders.Task {
	switch o.WaypointTask {
	case blocks.WaypointTaskTransport:
		return orders.Transport(o.TransportOrders)
	case blocks.WaypointTaskColonize:
		return orders.Colonize
	case blocks.WaypointTaskRemoteMining:
		return orders.RemoteMine
	case blocks.WaypointTaskMergeFleet:
		return orders.MergeFleet
	case blocks.WaypointTaskScrapFleet:
		return orders.ScrapFleet
	case blocks.WaypointTaskPatrol:
		return orders.Patrol(o.PatrolRange)
	default:
		return orders.NoTask
	}
}

// The number of the player who gets a fleet does not count the one who gives it.
func TestPatrolWarpAndTransferFleet(t *testing.T) {
	const giver = 1
	f := startOrdersOf(t, giver)
	home := orders.AtPlanet(homeworld, homeX, homeY)
	require.NoError(t, f.ChangeWaypoint(0, 0, home, 0, orders.PatrolAt(3, 8)))
	for _, to := range []int{0, 2, 15} {
		require.NoError(t, f.ChangeWaypoint(0, 0, home, 0, orders.TransferFleet(to)))
	}
	require.ErrorIs(t, f.ChangeWaypoint(0, 0, home, 0, orders.TransferFleet(giver)), orders.ErrInvalidOrder)
	require.ErrorIs(t, f.ChangeWaypoint(0, 0, home, 0, orders.PatrolAt(3, 11)), orders.ErrInvalidOrder)

	var stored []int
	for _, b := range written(t, f) {
		change, ok := b.(blocks.WaypointChangeTaskBlock)
		require.True(t, ok)
		stored = append(stored, change.SubTaskIndex)
	}
	assert.Equal(t, []int{8, 0, 1, 14}, stored)
	for i, to := range []int{0, 2, 15} {
		assert.Equal(t, to, blocks.TransferRecipient(stored[i+1], giver))
	}
}
