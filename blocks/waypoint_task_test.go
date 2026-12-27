package blocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWaypointBlock_TaskDetails(t *testing.T) {
	waypoint := func(task byte, more ...byte) *WaypointBlock {
		return NewWaypointBlock(GenericBlock{Decrypted: append([]byte{1, 0, 2, 0, 3, 0, 0x50 | task, 0x11}, more...)})
	}
	target := waypoint(WaypointTaskColonize)
	assert.Equal(t, WaypointTargetPlanet, target.PositionObjectType)
	assert.True(t, target.ValidTask)
	assert.False(t, target.NoAutoTrack)
	assert.Equal(t, []byte(target.Decrypted), target.Encode())
	patrol := waypoint(WaypointTaskPatrol, 7, 0, PatrolRangeAnyEnemy, 0)
	assert.Equal(t, 7, patrol.PatrolWarp)
	assert.Equal(t, PatrolRangeAnyEnemy, patrol.PatrolRange)
	assert.Equal(t, 3, waypoint(WaypointTaskPatrol, 7, 0, 3).PatrolRange)
	assert.Equal(t, 0, waypoint(WaypointTaskPatrol).PatrolRange)
	assert.Equal(t, 4, waypoint(WaypointTaskLayMines, 4, 0).LayMinesTime)
	assert.Equal(t, 2, waypoint(WaypointTaskTransfer, 2, 0).TransferTo)
}
