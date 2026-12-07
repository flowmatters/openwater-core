package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/flowmatters/openwater-core/models/routing"
)

type decayCase struct {
	inflowMass, inflow, outflow, volume []float64
	initial                             float64
}

func decayFixture() decayCase {
	return decayCase{
		inflowMass: []float64{0.5, 2, 0, 1, 0.2},
		inflow:     []float64{10, 40, 5, 20, 2},
		outflow:    []float64{8, 50, 1e-3, 15, 3},
		volume:     []float64{1e7, 1.1e7, 1.1e7, 1.12e7, 1.1e7},
		initial:    3e5,
	}
}

func runDecay(c decayCase, doDecay, bankFull, residence float64) (decayed, out []float64, final float64) {
	n := len(c.inflowMass)
	decayed = make([]float64, n)
	out = make([]float64, n)
	final = storageDissolvedDecay(c.inflowMass, c.inflow, c.outflow, c.volume,
		c.initial, 86400, doDecay, 2, bankFull, residence, decayed, out)
	return
}

func TestDissolvedDecayOffMatchesLumpedRouting(t *testing.T) {
	c := decayFixture()
	n := len(c.inflowMass)
	_, out, final := runDecay(c, 0, 0.04, 0.0075)

	lumpedOut := make([]float64, n)
	lumpedFinal := routing.LumpedConstituentTransport(c.inflowMass, make([]float64, n), c.outflow, c.volume,
		c.initial, 0, 0, 86400, lumpedOut, nil)

	assert.InDeltaSlice(t, lumpedOut, out, 1e-12)
	assert.InDelta(t, lumpedFinal, final, 1e-6)
}

func TestDissolvedDecayConservesMass(t *testing.T) {
	c := decayFixture()
	decayed, out, final := runDecay(c, 1, 0.04, 0.0075)

	in, gone := c.initial, final
	for i := range c.inflowMass {
		in += c.inflowMass[i] * 86400
		gone += decayed[i] + out[i]*86400
	}
	assert.InDelta(t, in, gone, 1e-6*in)
}

func TestDissolvedDecayAboveBankfullLosesProportion(t *testing.T) {
	c := decayFixture()
	decayed, out, _ := runDecay(c, 1, 0.04, 0.0075)

	// Day 0: proportion 0.0075/5 of stored plus inflow is lost; the rest mixes over outflow + volume.
	available := c.initial + c.inflowMass[0]*86400
	lost := available * 0.0075 / 5
	assert.InDelta(t, lost, decayed[0], 1e-9)
	expectedOut := (available - lost) / (c.outflow[0]*86400 + c.volume[0]) * c.outflow[0]
	assert.InDelta(t, expectedOut, out[0], 1e-12)
}

func TestDissolvedDecayBelowBankfullLosesStoredMass(t *testing.T) {
	c := decayFixture()
	decayed, out, final := runDecay(c, 1, 0.04, 0.0075)

	// Day 2 has outflow below bankfull and no inflow: everything stored is lost.
	_, _, storedBefore := runDecay(decayCase{c.inflowMass[:2], c.inflow[:2], c.outflow[:2], c.volume[:2], c.initial}, 1, 0.04, 0.0075)
	assert.InDelta(t, storedBefore, decayed[2], 1e-9)
	assert.Zero(t, out[2])
	assert.Greater(t, final, 0.0)
}

func TestDissolvedDecayZeroResidencePassesEverything(t *testing.T) {
	c := decayFixture()
	decayed, out, final := runDecay(c, 1, 0, 0)
	_, offOut, offFinal := runDecay(c, 0, 0, 0)
	for i := range decayed {
		assert.Zero(t, decayed[i])
	}
	assert.InDeltaSlice(t, offOut, out, 1e-12)
	assert.InDelta(t, offFinal, final, 1e-6)
}
