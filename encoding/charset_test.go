package encoding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacters(t *testing.T) {
	assert.Equal(t, []byte{'C', 0xE9, 's', 'a', 'r', ' ', 0x80, 0x9C, 0xFF}, ToFile("César €œÿ"))
	assert.Equal(t, "César €œÿ", FromFile([]byte{'C', 0xE9, 's', 'a', 'r', ' ', 0x80, 0x9C, 0xFF}))
	assert.Equal(t, []byte("? ? ?"), ToFile("星 🚀 \uFFFD"), "characters that do not exist in the files")
	assert.Equal(t, []byte{'C', 0xE9}, ToFile("C\xE9"), "bytes that are not UTF-8")
	assert.Equal(t, 5, Length("Césa\xE9"))

	every := make([]byte, 0x100)
	for i := range every {
		every[i] = byte(i)
	}
	assert.Equal(t, every, ToFile(FromFile(every)))
}

func TestStarsStringOutsideASCII(t *testing.T) {
	encoded := EncodeStarsString("Été")
	assert.Equal(t, []byte{4, 0xF9, 0xCA, 0xF9, 0xEF}, encoded, "three times half a byte for é, and one for t")
	decoded, err := DecodeStarsString(encoded)
	require.NoError(t, err)
	assert.Equal(t, "Été", decoded)
}
