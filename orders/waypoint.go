package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
)

const (
	maxFleetNumber     = 0x1FF
	maxCoordinate      = 0xFFFF
	maxObjectID        = 0xFFFF
	maxTransportAmount = 0xFFF
	maxWaypoint        = 127 // some blocks only have 7 bits for the index
)

// Target is the destination of a waypoint.
type Target struct {
	X, Y int
	kind int
	id   int
	// owner is the player owning the fleet if kind is a fleet
	owner int
}

// AtPlanet targets a planet. X and Y are the coordinates of the planet.
func AtPlanet(planetID, x, y int) Target {
	return Target{X: x, Y: y, kind: blocks.WaypointTargetPlanet, id: planetID}
}

// AtFleet targets a fleet and follows it if it moves.
func AtFleet(owner, fleetNumber, x, y int) Target {
	return Target{X: x, Y: y, kind: blocks.WaypointTargetFleet, id: fleetNumber, owner: owner}
}

// AtPoint targets a point in deep space.
func AtPoint(x, y int) Target {
	return Target{X: x, Y: y, kind: blocks.WaypointTargetDeepSpace}
}

// AtObject targets an object other than a planet or a fleet: a wormhole, a
// mineral packet, a minefield or the mystery trader.
func AtObject(objectID, x, y int) Target {
	return Target{X: x, Y: y, kind: blocks.WaypointTargetWormhole, id: objectID}
}

// Task is what a fleet does when it is at a waypoint.
type Task struct {
	kind      int
	param     int
	years     int // of mine laying: 0 if there is none
	transport [blocks.TransportCargoTypeCount]blocks.TransportOrder
}

// Tasks without parameters.
var (
	NoTask     = Task{kind: blocks.WaypointTaskNone}
	Colonize   = Task{kind: blocks.WaypointTaskColonize}
	RemoteMine = Task{kind: blocks.WaypointTaskRemoteMining}
	MergeFleet = Task{kind: blocks.WaypointTaskMergeFleet}
	ScrapFleet = Task{kind: blocks.WaypointTaskScrapFleet}
)

// Transport loads and unloads cargo. The index of an order is the type of
// cargo: blocks.CargoIronium to blocks.CargoFuel.
func Transport(cargo [blocks.TransportCargoTypeCount]blocks.TransportOrder) Task {
	return Task{kind: blocks.WaypointTaskTransport, transport: cargo}
}

// Forever is the duration of a task that stays until the fleet gets another order.
const Forever = 6

// LayMines lays mines where the fleet is, during 1 to 5 years or Forever.
func LayMines(years int) Task {
	return Task{kind: blocks.WaypointTaskLayMines, years: years}
}

// Patrol intercepts enemy fleets. The range is 0 for 50 light years, 1 for 100
// and so on, or blocks.PatrolRangeAnyEnemy.
func Patrol(patrolRange int) Task {
	return Task{kind: blocks.WaypointTaskPatrol, param: patrolRange}
}

func (f *File) checkFleet(number int) error {
	return inRange("fleet", number, 0, maxFleetNumber)
}

func (f *File) waypoint(fleet, index int, to Target, warp int, task Task) (*blocks.WaypointChangeTaskBlock, error) {
	if to.kind == 0 {
		return nil, fmt.Errorf("%w: waypoint without target", ErrInvalidOrder)
	}
	maxID := maxObjectID
	switch to.kind {
	case blocks.WaypointTargetPlanet:
		maxID = maxPlanetID
	case blocks.WaypointTargetFleet:
		maxID = maxFleetNumber
	}
	err := errors.Join(
		f.checkFleet(fleet),
		inRange("target", to.id, 0, maxID),
		inRange("target owner", to.owner, 0, 15),
		inRange("x", to.X, 0, maxCoordinate),
		inRange("y", to.Y, 0, maxCoordinate),
		inRange("warp", warp, 0, blocks.WarpStargate),
		inRange("patrol range", task.param, 0, blocks.PatrolRangeAnyEnemy),
	)
	if task.kind == blocks.WaypointTaskLayMines {
		err = errors.Join(err, inRange("years of mine laying", task.years, 1, Forever))
	}
	for _, o := range task.transport {
		err = errors.Join(err,
			inRange("transport action", o.Action, 0, blocks.TransportTaskSetWaypointTo),
			inRange("transport amount", o.Value, 0, maxTransportAmount),
		)
	}
	if err != nil {
		return nil, err
	}
	if to.kind == blocks.WaypointTargetDeepSpace {
		to.id = index // this is what the real client writes
	}
	return &blocks.WaypointChangeTaskBlock{
		FleetNumber:     fleet,
		FleetOwner:      f.Player(),
		WaypointIndex:   index,
		X:               to.X,
		Y:               to.Y,
		Target:          to.id,
		TargetOwner:     to.owner,
		TargetType:      to.kind,
		Warp:            warp,
		WaypointTask:    task.kind,
		ValidTask:       true,
		TransportOrders: task.transport,
		PatrolRange:     task.param,
		SubTaskIndex:    max(task.years-1, 0), // the game counts from 0
	}, nil
}

// AddWaypoint inserts a waypoint at the given index. Index 0 is the current
// position of the fleet, so the first destination has index 1.
// Use blocks.WarpStargate as warp to travel through stargates.
func (f *File) AddWaypoint(fleet, index int, to Target, warp int, task Task) error {
	if err := inRange("new waypoint", index, 1, maxWaypoint); err != nil {
		return err
	}
	b, err := f.waypoint(fleet, index, to, warp, task)
	if err != nil {
		return err
	}
	f.add(blocks.WaypointAddBlockType, b.Encode())
	return nil
}

// ChangeWaypoint replaces the target, speed and task of an existing waypoint.
// For index 0 the target must be where the fleet is: only the task changes,
// and it is executed before the fleet moves.
func (f *File) ChangeWaypoint(fleet, index int, to Target, warp int, task Task) error {
	if err := inRange("waypoint", index, 0, maxWaypoint); err != nil {
		return err
	}
	b, err := f.waypoint(fleet, index, to, warp, task)
	if err != nil {
		return err
	}
	f.add(blocks.WaypointChangeTaskBlockType, b.Encode())
	return nil
}

// DeleteWaypoint removes a waypoint. The following ones move down by one.
func (f *File) DeleteWaypoint(fleet, index int) error {
	if err := errors.Join(
		f.checkFleet(fleet),
		inRange("deleted waypoint", index, 1, maxWaypoint),
	); err != nil {
		return err
	}
	b := blocks.WaypointDeleteBlock{FleetNumber: fleet, FleetOwner: f.Player(), WaypointNumber: index}
	f.add(blocks.WaypointDeleteBlockType, b.Encode())
	return nil
}

// RepeatOrders makes a fleet go through its waypoints again and again, or stop
// doing it.
func (f *File) RepeatOrders(fleet int, repeat bool) error {
	if err := f.checkFleet(fleet); err != nil {
		return err
	}
	b := blocks.WaypointRepeatOrdersBlock{FleetNumber: fleet, FleetOwner: f.Player(), EnableRepeat: repeat}
	f.add(blocks.WaypointRepeatOrdersBlockType, b.Encode())
	return nil
}
