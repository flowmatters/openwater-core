package storage

import (
	"math"

	"github.com/flowmatters/openwater-core/models/routing"
)

/* OW-SPEC
StorageDissolvedDecay:
	symbol: SD
	inputs:
		inflowMass: kg.s^-1
		inflow: m^3.s^-1
		outflow: m^3.s^-1
		storageVolume: m^3
	states:
		storedMass: kg
	parameters:
		DeltaT: '[1,86400] Timestep, default=86400'
		doStorageDecay:
		annualReturnInterval:
		bankFullFlow:
		medianFloodResidenceTime:
	outputs:
		decayedMass: kg
		outflowMass: kg.s^-1
	implementation:
		function: storageDissolvedDecay
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
		lang: go
	tags:
		storage, sediment
*/

// storageDissolvedDecay follows Dynamic SedNet's SedNet_Storage_Dissolved_Decay.
//
// With decay on, each day starts from the mass available for outflow:
//   - outflow below bankFullFlow: the mass stored from previous days is all lost, and only the
//     day's inflow is available. (Source's C# never sets the day's processed load in this branch,
//     so it carries the previous day's value; this follows the evident intent instead.)
//   - otherwise: a proportion min(1, medianFloodResidenceTime/5) of stored mass plus inflow is lost.
//
// The available mass is then mixed over the day's outflow volume plus the end-of-day storage
// volume, as in LumpedConstituentRouting: outflow carries its share and the rest stays stored.
// With decay off this is exactly LumpedConstituentRouting with no lateral load.
func storageDissolvedDecay(inflowMass, storageInflow, storageOutflow, storageVolume []float64, // inputs
	initialStoredMass float64,
	deltaT, doStorageDecay, annualReturnInterval, bankFullFlow, medianFloodResidenceTime float64,
	decayedMass, outflowMass []float64) (storedMass float64) {

	decay := doStorageDecay >= 0.5
	propLost := 0.0
	if medianFloodResidenceTime > 0 {
		propLost = math.Min(1, medianFloodResidenceTime/5)
	}

	storedMass = initialStoredMass
	nDays := len(inflowMass)

	for i := 0; i < nDays; i++ {
		incomingMass := inflowMass[i] * deltaT
		outflowRate := storageOutflow[i]

		lost := 0.0
		available := storedMass + incomingMass
		if decay {
			if outflowRate < bankFullFlow {
				lost = storedMass
				available = incomingMass
			} else {
				lost = propLost * available
				available -= lost
			}
		}
		decayedMass[i] = lost

		workingVol := outflowRate*deltaT + storageVolume[i]
		if workingVol < routing.MINIMUM_VOLUME {
			storedMass = 0.0
			outflowMass[i] = 0.0
			continue
		}

		concentration := available / workingVol
		outflowMass[i] = concentration * outflowRate
		storedMass = concentration * storageVolume[i]
	}

	return
}
