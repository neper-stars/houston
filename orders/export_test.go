package orders

import "github.com/neper-stars/houston/data"

// ForDesigns gives a file that only knows what a player can build.
func ForDesigns(tech data.TechRequirements, race data.RaceTraits) *File {
	return &File{tech: tech, race: race, designs: map[designKey]bool{}}
}
