package orders

import (
	"errors"

	"github.com/neper-stars/houston/blocks"
)

const maxPlayers = 16

// Relations sets how the player considers the others. It takes one relation
// (blocks.RelationNeutral, RelationFriend or RelationEnemy) per player of the
// game, in order. The one of the player giving the orders is ignored.
func (f *File) Relations(relations []int) error {
	err := inRange("number of players", len(relations), f.Player()+1, maxPlayers)
	b := blocks.PlayersRelationChangeBlock{Relations: make([]int, len(relations))}
	for i, relation := range relations {
		if i == f.Player() {
			continue
		}
		err = errors.Join(err, inRange("relation", relation, blocks.RelationNeutral, blocks.RelationEnemy))
		b.Relations[i] = relation
	}
	if err != nil {
		return err
	}
	f.add(blocks.PlayersRelationChangeBlockType, b.Encode())
	return nil
}
