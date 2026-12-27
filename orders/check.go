package orders

import (
	"errors"
	"fmt"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/parser"
)

// submission is what the checks know about an order file.
type submission struct {
	turn   *File          // what the .m file says about the player
	orders []blocks.Block // blocks of the .x file
}

// checks are run by Check on every order file. Only add problems that were seen
// with the real host: refusing a file the host accepts prevents someone from
// playing.
var checks = []func(submission) error{
	checkBattlePlanNumbers,
}

// Check looks for orders that prevent the host from generating the turn, for all
// players, in an order file received from a player. It needs the .m file this
// player had for the same turn.
//
// The error tells all problems found and matches ErrInvalidOrder. A nil error does
// not mean the host will execute the orders, only that no known problem was found.
func Check(xFile, mFile []byte) (err error) {
	// Received files can hold anything, and the parser panics on some damaged ones.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: unreadable file: %v", ErrInvalidOrder, r)
		}
	}()
	list, err := parser.FileData(xFile).BlockList()
	if err != nil {
		return fmt.Errorf("%w: unreadable order file: %w", ErrInvalidOrder, err)
	}
	if len(list) == 0 {
		return fmt.Errorf("%w: empty order file", ErrInvalidOrder)
	}
	if h, ok := list[0].(blocks.FileHeader); !ok || h.FileType != blocks.FileTypeX {
		return fmt.Errorf("%w: not an order file (.x)", ErrInvalidOrder)
	}
	turn, err := New(mFile, Registration{})
	if err != nil {
		return err
	}
	var problems []error
	for _, check := range checks {
		problems = append(problems, check(submission{turn, list}))
	}
	return errors.Join(problems...)
}

// checkBattlePlanNumbers verifies that new battle plans take the first free number.
// Otherwise the host declares the file corrupt and waits for someone to close its
// error window. The orders are executed one by one: creating the missing plan later
// in the same file does not help.
func checkBattlePlanNumbers(s submission) error {
	plans := s.turn.battlePlans
	if plans == 0 {
		return nil // every player has plans: the .m file does not tell them
	}
	for _, b := range s.orders {
		plan, ok := b.(blocks.BattlePlanBlock)
		if !ok {
			continue
		}
		if plan.Deleted {
			if plan.PlanId == 0 {
				return fmt.Errorf("%w: the default battle plan cannot be deleted", ErrInvalidOrder)
			}
			if plan.PlanId < plans { // the host ignores the others
				plans--
			}
			continue
		}
		if plan.PlanId > plans {
			return fmt.Errorf("%w: battle plan %d (%q) skips a number, the next new plan must be %d",
				ErrInvalidOrder, plan.PlanId, plan.Name, plans)
		}
		plans = max(plans, plan.PlanId+1)
	}
	return nil
}
