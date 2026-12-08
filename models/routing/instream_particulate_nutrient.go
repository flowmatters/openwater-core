package routing

import (
	"math"
)

/*OW-SPEC
InstreamParticulateNutrient:
	symbol: PN
	inputs:
		incomingMassUpstream:
		incomingMassLateral:
		reachVolume:
		outflow:
		streambankErosion:
		lateralSediment:
		floodplainDepositionFraction:
		channelDepositionFraction:
  states:
		instreamStoredMass:
		channelStoredMass:
	parameters:
		particulateNutrientConcentration: '[0,1] Proportion of sediment mass, default=0'
		soilPercentFine:
		durationInSeconds: '[1,86400] Timestep, default=86400'
	outputs:
		loadDeposited:
	  loadFromStreambank:
		loadDownstream:
		loadToFloodplain:
	implementation:
		function: instreamParticulateNutrient
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
		lang: go
	tags:
		sediment transport
*/

// Port of SedNet_InStream_ParticulateNut_Model.runTimeStep. Floodplain and channel deposition
// follow the fractions computed by the fine sediment model (InstreamFineSediment).
func instreamParticulateNutrient(incomingMassUpstream, incomingMassLateral, reachVolume, outflow,
	streamBankErosion, lateralSediment, floodplainDepositionFraction, channelDepositionFraction []float64,
	initialInstreamStoredMass, initialChannelStoredMass float64,
	particulateNutrientConcentration, soilPercentFine, durationInSeconds float64,
	loadDeposited, loadFromStreambank, loadDownstream, loadToFloodplain []float64) (instreamStoredMass, channelStoredMass float64) {
	n := len(incomingMassUpstream)

	instreamStoredMass = initialInstreamStoredMass
	channelStoredMass = initialChannelStoredMass

	for i := 0; i < n; i++ {
		incomingUpstream := incomingMassUpstream[i] * durationInSeconds
		incomingLateral := incomingMassLateral[i] * durationInSeconds

		totalDailyConstsituentMass := instreamStoredMass + incomingUpstream + incomingLateral

		// Only include the lateral nutrient load in the mass subject to deposition when there is also
		// a lateral sediment load. This covers FUs that provide a nutrient load (eg DWC) but no
		// sediment load. It makes very little difference overall.
		totalDailyConstsituentMassForDepositionProcesses := instreamStoredMass + incomingUpstream
		if lateralSediment[i] > 0.0 {
			totalDailyConstsituentMassForDepositionProcesses += incomingLateral
		}

		if totalDailyConstsituentMassForDepositionProcesses < 0.0 {
			totalDailyConstsituentMassForDepositionProcesses = 0.0
		}

		//stream bank generation
		streamBankParticulate := streamBankErosion[i] * particulateNutrientConcentration
		loadFromStreambank[i] = streamBankParticulate
		streamBankParticulate = streamBankParticulate * durationInSeconds
		totalDailyConstsituentMass += streamBankParticulate
		totalDailyConstsituentMassForDepositionProcesses += streamBankParticulate * (soilPercentFine / 100)

		//Deposition on floodplain
		fpDepositionFraction := math.Min(math.Max(floodplainDepositionFraction[i], 0.0), 1.0)
		nutrientDailyDepositedFloodPlain := fpDepositionFraction * totalDailyConstsituentMassForDepositionProcesses
		loadToFloodplain[i] = nutrientDailyDepositedFloodPlain / durationInSeconds

		// Floodplain deposition is intentionally not removed before applying the channel deposition
		// fraction, as the fine sediment model's channel fraction is also relative to the pre-floodplain total.

		//Deposition/remobilisation in stream bed (negative value is remobilisation)
		//Potentially the sed model could have re-mobilised with 'zero' existing constituent mass...
		//But there's not much we can do about that
		bedDepositSignal := channelDepositionFraction[i]
		bedExchange := 0.0

		if bedDepositSignal >= 0 { // Fraction of working mass is deposited
			bedExchange = math.Min(bedDepositSignal*totalDailyConstsituentMassForDepositionProcesses,
				totalDailyConstsituentMassForDepositionProcesses-nutrientDailyDepositedFloodPlain)
			channelStoredMass += bedExchange
		} else {
			// A negative signal remobilises that fraction of the working mass.
			// TODO: remobilisation isn't limited by channelStoredMass, which can go negative.
			resuspension := -bedDepositSignal * totalDailyConstsituentMassForDepositionProcesses
			channelStoredMass -= resuspension
			bedExchange = -resuspension
		}

		netLoss := nutrientDailyDepositedFloodPlain + bedExchange
		amountLeft := totalDailyConstsituentMass - netLoss

		// copied from lumped constituent - should refactor
		outflowRate := outflow[i]
		outflowV := outflowRate * durationInSeconds
		storedV := reachVolume[i]

		workingVol := outflowV + storedV
		if workingVol < MINIMUM_VOLUME {
			instreamStoredMass = 0.0 // No water: remaining mass is discarded, not carried in storage.
			loadDownstream[i] = 0.0
			continue
		}

		concentration := amountLeft / workingVol
		instreamStoredMass = concentration * storedV

		outflowLoad := concentration * outflowRate

		loadDownstream[i] = outflowLoad
		loadDeposited[i] = bedExchange
	}

	return
}
