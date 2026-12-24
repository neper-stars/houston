package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPlanetHasScanner(t *testing.T) {
	for name, tt := range map[string]struct {
		installations bool
		scanner       int
		want          bool
	}{
		"homeworld, first type":        {true, 0, true},
		"another type":                 {true, 3, true},
		"none":                         {true, ScannerNone, false},
		"new colony, no installations": {false, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			p := &PlanetEntity{HasInstallations: tt.installations, ScannerID: tt.scanner}
			assert.Equal(t, tt.want, p.HasScanner())
		})
	}
}

// The first mines of a new colony must not come with a scanner.
func TestPlanetSetInstallations_NoScanner(t *testing.T) {
	p := &PlanetEntity{}
	p.SetInstallations(10, 0, 0)
	assert.True(t, p.HasInstallations)
	assert.False(t, p.HasScanner())
	assert.Equal(t, ScannerNone, p.ScannerID)

	p.SetScannerID(0)
	assert.True(t, p.HasScanner())
	p.SetInstallations(0, 0, 0)
	assert.True(t, p.HasScanner(), "the scanner stays")
}
