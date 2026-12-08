package routing

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The point source is added whenever water is in or passing through the reach,
// with decay on or off. Source's model only adds it when the reach holds water
// at the end of the step; openwater deliberately doesn't follow that guard.
func TestDissolvedNutrientPointSourceWheneverWaterFlows(t *testing.T) {
	const (
		dt         = 86400.0
		annualLoad = 365.25 * 86400 // kg/yr: 1 kg/s once converted
		perSecond  = 1.0
	)
	upstream := []float64{0, 0, 0, 0}
	lateral := []float64{0.5, 0, 0, 0.5}
	// Day 1 passes water but ends empty; day 2 has no water at all.
	reachVolume := []float64{1e5, 0, 0, 1e5}
	outflow := []float64{1, 0.2, 0, 1}

	for _, doDecay := range []float64{0, 1} {
		fpFraction := make([]float64, 4)
		decayed := make([]float64, 4)
		down := make([]float64, 4)
		floodplain := make([]float64, 4)
		fromPoint := make([]float64, 4)

		instreamDissolvedNutrient(upstream, lateral, reachVolume, outflow, fpFraction,
			0, doDecay, annualLoad, 1, 10, 1000, 0, dt,
			decayed, down, floodplain, fromPoint)

		assert.Greater(t, down[1], 0.0, "doDecay=%v: water passing through carries the point source", doDecay)
		assert.Zero(t, down[2], "doDecay=%v: no water, nothing goes downstream", doDecay)
	}
}
