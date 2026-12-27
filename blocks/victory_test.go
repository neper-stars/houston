package blocks

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/neper-stars/houston/data"
)

func TestPlanetsBlock_NumCriteriaMet(t *testing.T) {
	p := PlanetsBlock{}
	p.VictoryConditions[data.VictoryIdxNumCriteriaMet] = 3
	assert.Equal(t, 0, p.GetVictoryConditions().NumCriteriaMetValue)
	for _, idx := range []int{data.VictoryIdxOwnsPercentPlanets, data.VictoryIdxAttainsTechLevel} {
		p.VictoryConditions[idx] = data.VictoryConditionEnabledBit
	}
	assert.Equal(t, 2, p.GetVictoryConditions().NumCriteriaMetValue, "never more than the conditions in use")
	p.VictoryConditions[data.VictoryIdxNumCriteriaMet] = 1
	assert.Equal(t, 1, p.GetVictoryConditions().NumCriteriaMetValue)
}
