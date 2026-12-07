package storage

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/flowmatters/openwater-core/sim"
)

// Rain onto a storage whose area is proportional to its volume (A = k V), with
// no inflow or release, grows the volume exponentially through the day:
// V1 = V0 exp(k r). Nothing is released, so the release test alone would take
// the day in one step; the area test must refine it.
func TestRainOnGrowingAreaIsIntegratedThroughTheDay(t *testing.T) {
	const (
		k        = 10.0 // area per unit volume, m^-1
		rainMM   = 100.0
		v0       = 1e6
		deltaT   = 86400.0
		topLevel = 10.0
	)
	levels := []float64{0, topLevel}
	volumes := []float64{0, 1e8}
	areas := []float64{0, k * 1e8}
	zero := []float64{0, 0}

	volumeTS := make([]float64, 1)
	outflowTS := make([]float64, 1)
	rainVol := make([]float64, 1)
	evapVol := make([]float64, 1)
	sink := sim.NewReportSink(1, storageReportCount(), sim.SevWarning, 100)

	storageWaterBalance([]float64{rainMM}, []float64{0}, []float64{0}, []float64{0},
		[]float64{0}, []float64{0}, v0, 0, k*v0, deltaT, 2,
		levels, volumes, areas, zero, zero,
		volumeTS, outflowTS, rainVol, evapVol, sink.Cell(0))

	expected := v0 * math.Exp(k*rainMM/1000)
	assert.InEpsilon(t, expected, volumeTS[0], 1e-3, "end-of-day volume")
	assert.InEpsilon(t, expected-v0, rainVol[0]*deltaT, 1e-3, "rainfall volume accounts for the growth")
}
