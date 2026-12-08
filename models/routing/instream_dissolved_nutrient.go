package routing

import (
	"math"

	"github.com/flowmatters/openwater-core/conv/rough"
	"github.com/flowmatters/openwater-core/conv/units"
)

/*OW-SPEC
InstreamDissolvedNutrientDecay:
	symbol: DN
	inputs:
		incomingMassUpstream:
		incomingMassLateral:
		reachVolume:
		outflow:
		floodplainDepositionFraction:
  states:
		totalStoredMass:
	parameters:
		doDecay:
		pointSourceLoad:
		linkHeight:
		linkWidth:
		linkLength:
		uptakeVelocity:
		durationInSeconds: '[1,86400] Timestep, default=86400'
	outputs:
		decayedLoad:
		loadDownstream:
		loadToFloodplain:
		loadFromPointSource:
	implementation:
		function: instreamDissolvedNutrient
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
		lang: go
	tags:
		sediment transport
*/

// TODO: doDecay switches between two quite different models (lumped routing with a point
// source, and the Source in-stream decay). Consider splitting them when the decay branch is
// rewritten.

// Port of SedNet_InStream_DissolvedNut_Model.runTimeStep.
func instreamDissolvedNutrient(incomingMassUpstream, incomingMassLateral, reachVolume, outflow, floodplainDepositionFraction []float64,
	storedMass float64,
	doDecay, pointSourceLoad, linkHeight, linkWidth, linkLength, uptakeVelocity, durationInSeconds float64,
	decayedLoad, loadDownstream, loadToFloodplain, loadFromPointSource []float64) float64 {
	n := len(incomingMassUpstream)
	prevVolume := reachVolume[0]

	timeStepInDays := units.SECONDS_PER_DAY / durationInSeconds

	pointSourcePerSecond := pointSourceLoad / (rough.DAYS_PER_YEAR * units.SECONDS_PER_DAY)

	if doDecay < 0.5 {
		storedMass = LumpedConstituentTransport(
			incomingMassUpstream, incomingMassLateral, outflow, reachVolume,
			storedMass,
			0, pointSourcePerSecond, durationInSeconds,
			loadDownstream, loadFromPointSource)
		return storedMass
	}

	for i := 0; i < n; i++ {

		reachVolumeNow := reachVolume[i]
		incomingMassUpstreamNow := incomingMassUpstream[i]
		incomingMassLateralNow := incomingMassLateral[i]
		outflowNow := outflow[i]

		incomingMassNow := incomingMassUpstreamNow + incomingMassLateralNow
		totalConstsituentLoad := storedMass + incomingMassNow

		pointSourceLoad_kg := 0.0
		// Added whenever water is in or passing through the reach (Source only adds it when
		// the reach holds water at the end of the step, a guard openwater does not need).
		if reachVolumeNow > 0 || outflowNow > 0 {
			pointSourceLoad_kg = pointSourcePerSecond
		}

		// Mass stored in the reach before this step's inflows were added.
		constituentStoragePriorToInflows := totalConstsituentLoad - incomingMassNow

		totalConstsituentLoad += pointSourceLoad_kg

		loadOut := constituentStoragePriorToInflows

		waterDepth := 0.0

		dailyDecayedConstituentLoad := 0.0
		effectiveDecayCoefficient := 0.0
		decayCoefficient := 1000.0

		travelTimeInSeconds := 0.0

		//Get the average Storage for beginning and end of timestep
		//Use this to give our Depth (stage Height)
		avStorage := (reachVolumeNow + prevVolume) / 2

		//Average depth of water, limited to linkHeight
		waterDepth = math.Min(linkHeight, avStorage/(linkLength*linkWidth))
		crossAreaSection_m2 := waterDepth * linkWidth

		//Now we can calculate an average rate of flow (m/s), and a travel time
		//Assuming that geometries dont change and velocity is constant for the day

		flowVelocity := 0.0
		outflowRate := outflowNow

		if crossAreaSection_m2 > 0 {
			if outflowRate > 0 {
				flowVelocity = outflowRate / crossAreaSection_m2
			}

			if flowVelocity > 0 {
				travelTimeInSeconds = linkLength / flowVelocity
			}
		}

		//Now decay coefficient
		if waterDepth > 0 {
			decayCoefficient = uptakeVelocity / waterDepth
		}

		//Should be zero if decayCoefficient has remained 1000
		effectiveDecayCoefficient = math.Exp(-1 * decayCoefficient * timeStepInDays)

		DailyLateralLoad_Kg_per_s := incomingMassLateralNow + pointSourceLoad_kg

		// Everything available this step: prior storage, inflows and point source.
		allAvailConstit := totalConstsituentLoad

		if effectiveDecayCoefficient <= 0 {
			loadDownstream[i] = totalConstsituentLoad

			dailyDecayedConstituentLoad = 0
		} else if travelTimeInSeconds <= durationInSeconds {
			//All constituent is subject to decay AND leaves the link

			loadOut = allAvailConstit * effectiveDecayCoefficient
			dailyDecayedConstituentLoad = allAvailConstit - loadOut

			loadDownstream[i] = allAvailConstit - dailyDecayedConstituentLoad

		} else { //travelTimeInSeconds > durationInSeconds
			// In Source, this case leaves some load in storage and sets a specific outflow rate,
			// which the Dynamic SedNet spec document acknowledges is contradictory to all other
			// Dynamic SedNet stream models, where storage and outflow are apportioned by concentration.
			// The storage part of the Source calculation is not ported here.

			loadOut = (DailyLateralLoad_Kg_per_s + constituentStoragePriorToInflows) * (durationInSeconds / travelTimeInSeconds) * effectiveDecayCoefficient

			dailyDecayedConstituentLoad = allAvailConstit - loadOut

			decayedLoad[i] = dailyDecayedConstituentLoad
			loadDownstream[i] = allAvailConstit - dailyDecayedConstituentLoad // Is this just loadOut?
			loadFromPointSource[i] = pointSourceLoad_kg
		}

		prevVolume = reachVolumeNow

	}
	return storedMass
}
