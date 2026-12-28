package orders_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neper-stars/houston/blocks"
	"github.com/neper-stars/houston/orders"
	"github.com/neper-stars/houston/parser"
)

func TestSendMessage(t *testing.T) {
	f := startOrders(t)
	require.NoError(t, f.SendMessage(orders.Everybody, 0, "Hello"))
	require.NoError(t, f.Research(50, orders.Energy, orders.SameField))
	require.NoError(t, f.SendMessage(1, 3, "Été ?\r\n###"))
	assert.Equal(t, 3, f.Len())

	list := written(t, f)
	require.Len(t, list, 3)
	assert.Equal(t, blocks.ResearchChangeBlockType, list[0].BlockTypeID(), "the messages are after the orders")
	all, ok := list[1].(blocks.MessageBlock)
	require.True(t, ok)
	assert.True(t, all.IsBroadcast())
	assert.Equal(t, me, all.SenderId)
	assert.Equal(t, "Hello", all.Message)
	one, ok := list[2].(blocks.MessageBlock)
	require.True(t, ok)
	assert.Equal(t, 2, one.ReceiverId)
	assert.Equal(t, 3, one.InReplyTo)
	assert.Equal(t, "Été ?\r\n###", one.Message)

	data, err := f.Bytes()
	require.NoError(t, err)
	file, err := parser.FileData(data).BlockList()
	require.NoError(t, err)
	hash, ok := file[1].(blocks.FileHashBlock)
	require.True(t, ok)
	assert.Equal(t, 2+2, hash.OrdersSize, "without the messages")
}

func TestSendMessage_Invalid(t *testing.T) {
	f := startOrders(t)
	long := strings.Repeat("é", orders.MaxMessage)
	for name, err := range map[string]error{
		"nobody": f.SendMessage(16, 0, "Hello"), "nothing": f.SendMessage(1, 0, ""), "too long": f.SendMessage(1, 0, long+"!"),
		"message": f.SendMessage(1, -1, "Hello"),
	} {
		assert.ErrorIs(t, err, orders.ErrInvalidOrder, name)
	}
	assert.Zero(t, f.Len(), "refused orders must not be written")
	assert.NoError(t, f.SendMessage(1, 0, long))
}
