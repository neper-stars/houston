package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/encoding"
)

const (
	maxBattlePlan     = 15
	maxBattlePlanName = 31
)

// BattlePlan tells the fleets using it how to fight.
type BattlePlan struct {
	Name            string
	Tactic          int  // One of the blocks.Tactic constants
	DumpCargo       bool // Drop the cargo before fighting
	PrimaryTarget   int  // One of the blocks.Target constants
	SecondaryTarget int  // One of the blocks.Target constants
	AttackWho       int  // One of the blocks.Attack constants, or AttackPlayerBase + player
}

// SetBattlePlan creates or replaces a battle plan. Plans are numbered from 0
// (the default plan): a new plan takes the first free number. When a number is
// skipped, the host declares the whole order file corrupt and waits for someone to
// close its error window.
//
// The default plan cannot attack a single player: this is the "friendly fire"
// exploit described in reversing_notes/exploits.md. See ForRepairedHost.
func (f *File) SetBattlePlan(id int, p BattlePlan) error {
	maxAttack := blocks.AttackPlayerBase + maxPlayers - 1
	if id == 0 && !f.repairedHost {
		maxAttack = blocks.AttackEveryone
	}
	if err := errors.Join(
		inRange("battle plan", id, 0, min(f.battlePlans, maxBattlePlan)),
		inRange("length of the plan name", encoding.Length(p.Name), 1, maxBattlePlanName),
		inRange("tactic", p.Tactic, blocks.TacticDisengage, blocks.TacticMaximizeDamage),
		inRange("primary target", p.PrimaryTarget, blocks.TargetNone, blocks.TargetFreighters),
		inRange("secondary target", p.SecondaryTarget, blocks.TargetNone, blocks.TargetFreighters),
		inRange("attack policy", p.AttackWho, blocks.AttackNobody, maxAttack),
	); err != nil {
		return err
	}
	b := blocks.BattlePlanBlock{
		OwnerPlayerId:   f.Player(),
		PlanId:          id,
		Tactic:          p.Tactic,
		DumpCargo:       p.DumpCargo,
		PrimaryTarget:   p.PrimaryTarget,
		SecondaryTarget: p.SecondaryTarget,
		AttackWho:       p.AttackWho,
		Name:            p.Name,
	}
	f.add(blocks.BattlePlanBlockType, b.Encode())
	f.battlePlans = max(f.battlePlans, id+1)
	return nil
}

// DeleteBattlePlan removes a battle plan. The plans after it, and those of the
// fleets, take the number before theirs: the fleets that used it get the plan
// before it. The default plan cannot be deleted.
func (f *File) DeleteBattlePlan(id int) error {
	if err := inRange("battle plan to delete", id, 1, f.battlePlans-1); err != nil {
		return err
	}
	b := blocks.BattlePlanBlock{OwnerPlayerId: f.Player(), PlanId: id, Deleted: true}
	f.add(blocks.BattlePlanBlockType, b.Encode())
	f.battlePlans--
	return nil
}

// UseBattlePlan gives a battle plan to a fleet. The plan can be one created
// earlier in the same file.
func (f *File) UseBattlePlan(fleet, id int) error {
	if err := errors.Join(
		f.checkFleet(fleet),
		inRange("battle plan", id, 0, f.battlePlans-1),
	); err != nil {
		return fmt.Errorf("battle plan of fleet %d: %w", fleet, err)
	}
	b := blocks.SetFleetBattlePlanBlock{FleetNumber: fleet, FleetOwner: f.Player(), BattlePlanIndex: id}
	f.add(blocks.SetFleetBattlePlanBlockType, b.Encode())
	return nil
}
