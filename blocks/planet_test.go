package blocks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The file only has the fractions that are not 0, after a byte that tells which.
func TestPlanetFractions(t *testing.T) {
	// planet 5 of nobody, normal scan; fractions of Ironium and Germanium; concentrations; environment
	b := NewPartialPlanetBlock(GenericBlock{Decrypted: DecryptedData{5, 0xF8, 0x03, 0, 0b010001, 200, 17, 60, 70, 80, 41, 42, 43}})
	assert.Equal(t, []int{200, 0, 17}, []int{b.IroniumFraction, b.BoraniumFraction, b.GermaniumFraction})
	assert.Equal(t, []int{60, 70, 80}, []int{b.IroniumConc, b.BoraniumConc, b.GermaniumConc})
	assert.Equal(t, []int{41, 42, 43}, []int{b.Gravity, b.Temperature, b.Radiation})
}
