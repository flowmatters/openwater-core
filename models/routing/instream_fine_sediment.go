package routing

import (
	"math"

	"github.com/flowmatters/openwater-core/conv/units"
)

/*OW-SPEC
InstreamFineSediment:
	symbol: FS
	inputs:
		upstreamMass:
		lateralMass:
		reachLocalMass:
		reachVolume:
		outflow:
  states:
		channelStoreFine:
		totalStoredMass:
	parameters:
		bankFullFlow:
		fineSedSettVelocityFlood:
		floodPlainArea:
		linkWidth:
		linkLength:
		linkSlope:
		bankHeight:
		propBankHeightForFineDep:
		sedBulkDensity:
		manningsN:
		fineSedSettVelocity:
		fineSedReMobVelocity:
		durationInSeconds: '[1,86400] Timestep, default=86400'
		fractionOverbankToFloodplain: '[0,1] Proportion of overbank flow (flow above bankFullFlow) that reaches the floodplain, default=1'
	outputs:
		loadDownstream:
		loadToFloodplain:
		loadToChannelDeposition:
		floodplainDepositionFraction:
		channelDepositionFraction:
	implementation:
		function: instreamFineSediment
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
		lang: go
	tags:
		sediment transport
*/

// Port of SedNet_InStream_Fine_Sediment_Model.runTimeStep, using the empirical floodplain
// deposition method.
func instreamFineSediment(upstreamMass, lateralMass, reachLocalMass, reachVolume, outflow []float64,
	channelStoreFine, totalStoredMass float64,
	bankFullFlow, fineSedSettVelocityFlood, floodPlainArea,
	linkWidth, linkLength, linkSlope, bankHeight,
	propBankHeightForFineDep, sedBulkDensity, manningsN,
	fineSedSettVelocity, fineSedReMobVelocity, durationInSeconds,
	fractionOverbankToFloodplain float64,
	loadDownstream, loadToFloodplain, loadToChannelDeposition, floodplainDepositionFraction, channelDepositionFraction []float64) (float64, float64) {

	if bankFullFlow <= 1e-8 {
		totalStoredMass = LumpedConstituentTransport(
			upstreamMass, lateralMass, outflow, reachVolume,
			totalStoredMass,
			0, 0.0, durationInSeconds,
			loadDownstream, nil)
		return channelStoreFine, totalStoredMass
	}

	n := len(reachVolume)

	linkArea := linkWidth * linkLength
	maxStorage := propBankHeightForFineDep * bankHeight * linkArea * sedBulkDensity * units.TONNES_TO_KG

	if channelStoreFine < 0.0 {
		// Treat initial value as proportion of maxStorage
		channelStoreFine = math.Abs(channelStoreFine) * maxStorage
	}

	for i := 0; i < n; i++ {
		// Inflows are rates (kg/s, m^3/s); reach volume is in m^3 and stored masses in kg.
		// All sediment in the link and the floodplain is treated as fully mixed each timestep.
		incomingMassNow := (upstreamMass[i] + lateralMass[i] + reachLocalMass[i]) * durationInSeconds
		outflowRate := outflow[i]
		outflowNow := outflowRate * durationInSeconds
		reachVolumeNow := reachVolume[i]

		totalDailyConstituentMass := totalStoredMass + incomingMassNow
		totalVolume := reachVolumeNow + outflowNow

		//Use this for assessing proportions deposited on floodplain and stream bed
		combinedConstituentStorageBeforeDeposition := totalDailyConstituentMass

		floodPlainDepositionFine_Kg_per_Day := floodPlainDepositionEmperical(outflowRate, totalDailyConstituentMass,
			bankFullFlow, fineSedSettVelocityFlood, floodPlainArea, fractionOverbankToFloodplain)
		//Remove flood plain deposited material from Constituent Storage
		totalDailyConstituentMass -= floodPlainDepositionFine_Kg_per_Day

		proportionDepositedFloodplain := 0.0
		//Stop division by zero
		if combinedConstituentStorageBeforeDeposition > 0 {
			proportionDepositedFloodplain = floodPlainDepositionFine_Kg_per_Day / combinedConstituentStorageBeforeDeposition
		}

		//This will modify netStreamDepositionFineSed as it processes
		//will only access the amoutn left for deposition that has remained post-flood assessment
		netStreamDepositionFineSed := inChannelStorage(outflowRate, totalVolume, totalDailyConstituentMass, channelStoreFine,
			linkWidth, linkSlope, manningsN, fineSedSettVelocity, fineSedReMobVelocity, maxStorage)

		proportionDepositedChannel := 0.0
		//Stop division by zero
		if combinedConstituentStorageBeforeDeposition > 0 {
			proportionDepositedChannel = netStreamDepositionFineSed / combinedConstituentStorageBeforeDeposition
		}

		channelStoreFine += netStreamDepositionFineSed
		totalDailyConstituentMass -= netStreamDepositionFineSed

		// Remaining mass is apportioned to outflow and storage by concentration.
		outflowLoad := 0.0

		if totalVolume > 0 {
			concentration := totalDailyConstituentMass / totalVolume
			totalStoredMass = concentration * reachVolumeNow
			outflowLoad = concentration * outflowRate
		} else {
			totalStoredMass = 0.0 // No water: remaining mass is discarded, not carried in storage.
		}

		loadDownstream[i] = outflowLoad
		loadToFloodplain[i] = floodPlainDepositionFine_Kg_per_Day / durationInSeconds
		floodplainDepositionFraction[i] = proportionDepositedFloodplain
		channelDepositionFraction[i] = proportionDepositedChannel
		loadToChannelDeposition[i] = netStreamDepositionFineSed
	}

	return channelStoreFine, totalStoredMass
}

func floodPlainDepositionEmperical(outflow, totalDailyConstituentMass,
	bankFullFlow, fineSedSettVelocityFlood, floodPlainArea, fractionOverbankToFloodplain float64) float64 {

	if (outflow < bankFullFlow) || (bankFullFlow == 0.0) {
		return 0.0
	}

	FloodPlainDepositionFine_Kg_per_Day := 0.0

	// Only the specified fraction of overbank flow reaches the floodplain
	Qf := (outflow - bankFullFlow) * fractionOverbankToFloodplain
	if Qf <= 0.0 {
		return 0.0
	}
	FloodFlowProp := Qf / outflow
	expTerm := -1 * ((fineSedSettVelocityFlood * floodPlainArea) / Qf)

	//This will be zero if FloodPlainArea_M2 is zero
	FloodPlainDepositionFine_Kg_per_Day = totalDailyConstituentMass * FloodFlowProp * (1.0 - math.Exp(expTerm))

	//safety net, shouldn't happen given the eqn above
	if FloodPlainDepositionFine_Kg_per_Day > totalDailyConstituentMass {
		FloodPlainDepositionFine_Kg_per_Day = totalDailyConstituentMass
	}

	return FloodPlainDepositionFine_Kg_per_Day
}

// inChannelStorage returns the net deposition to the long term channel store (negative for
// remobilisation), in kg. Not to be confused with the much more transient storage in flow routing.
func inChannelStorage(outflow, totalVolume, totalDailyConstituentMass, initialChannelStore,
	linkWidth, linkSlope, manningsN,
	fineSedSettVelocity, fineSedReMobVelocity, maxStorage float64) float64 {

	if totalVolume <= 0 {
		return 0.0
	}

	// Sub-streams are not modelled, so this segment has the whole stream footprint.
	// (In Source this is thisSegChannelFootprint / (subStreamsFootprintArea + linkArea),
	// which is 1 for subcatchments with no sub-streams.)
	propTotalStreamFootprint := 1.0

	loadInStreamBeforeDep_tons := totalDailyConstituentMass * units.KG_TO_TONNES
	loadInThisSegBeforeDep_tons := propTotalStreamFootprint * loadInStreamBeforeDep_tons

	outflowVal := outflow * propTotalStreamFootprint

	//multiply by seconds_in_one_day to get t/d, not t/s

	STC_Dep_t := (0.1 * (math.Pow(outflowVal, 1.4) * math.Pow(linkSlope, 1.3)) /
		(fineSedSettVelocity * math.Pow(linkWidth, 0.4) * math.Pow(manningsN, 0.6))) * units.SECONDS_PER_DAY
	STC_Mob_t := (0.1 * (math.Pow(outflowVal, 1.4) * math.Pow(linkSlope, 1.3)) /
		(fineSedReMobVelocity * math.Pow(linkWidth, 0.4) * math.Pow(manningsN, 0.6))) * units.SECONDS_PER_DAY

	if loadInThisSegBeforeDep_tons > STC_Dep_t {
		//Threshold of dep less than our load, so must be some deposition (and therefore no remobilisation)
		//Can only deposit as much as we have room for (thus checking how much 'room' is left)

		// Deposition is the water-column load above transport capacity (the channel store doesn't
		// count), limited by the room left in the store. It is returned as an amount for the caller
		// to subtract, rather than recomputing the remaining load here, which avoids rounding errors
		// that could make the stored mass negative.
		availDepFromStorage := (loadInThisSegBeforeDep_tons - STC_Dep_t) * units.TONNES_TO_KG

		return math.Min(availDepFromStorage, maxStorage-(propTotalStreamFootprint*initialChannelStore))

	} else if loadInThisSegBeforeDep_tons < STC_Mob_t {

		//Some remobilisation
		availReMob := (STC_Mob_t - loadInThisSegBeforeDep_tons) * units.TONNES_TO_KG

		return -math.Min(availReMob, (propTotalStreamFootprint * initialChannelStore))
	}

	return 0.0
}

/*
NOTES:

* Can this model be split up? Bank erosion, sediment deposition, etc?
* And related to coarse sediment model, how?

*/
