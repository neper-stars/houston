package orders

import (
	"errors"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/encoding"
)

// Everybody is the receiver of a message to all the other players.
const Everybody = -1

const (
	// MaxMessage is how many characters the game lets a player write in a message. An end of line is two of them: "\r\n".
	MaxMessage = 968

	maxInReplyTo = 0xFFFF
)

// SendMessage sends a text to a player (0-15), or to Everybody. inReplyTo is the place, from 0, of the message that the
// player was reading in their list: only their own copy of the game uses it, to find the reply again.
func (f *File) SendMessage(to, inReplyTo int, text string) error {
	if err := errors.Join(
		inRange("player", to, Everybody, maxPlayers-1),
		inRange("message", inReplyTo, 0, maxInReplyTo),
		inRange("length of the message", encoding.Length(text), 1, MaxMessage),
	); err != nil {
		return err
	}
	b := blocks.MessageBlock{SenderId: f.Player(), ReceiverId: to + 1, InReplyTo: inReplyTo, Message: text}
	f.messages = append(f.messages, encodedBlock{blocks.MessageBlockType, b.Encode()})
	return nil
}
