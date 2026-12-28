package orders

import "github.com/neper-stars/houston/data"

// AsRace makes the file accept what another race can do. The host does not check all of it.
func (f *File) AsRace(prt int) { f.race.PRT = prt }

// ForDesigns gives a file that only knows what a player can build.
func ForDesigns(tech data.TechRequirements, race data.RaceTraits) *File {
	return &File{tech: tech, race: race, designs: map[designKey]bool{}}
}
