package routing

/*OW-SPEC
InstreamCoarseSediment:
	symbol: CS
	inputs:
		upstreamMass:
		lateralMass:
		reachLocalMass:
  states:
		channelStore:
		totalStoredMass:
	parameters:
		durationInSeconds: '[1,86400] Timestep, default=86400'
	outputs:
		loadDownstream:
	implementation:
		function: instreamCoarseSediment
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
		lang: go
	tags:
		sediment transport
*/

// Port of SedNet_InStream_Coarse_Sediment_Model.runTimeStep.
func instreamCoarseSediment(upstreamMass, lateralMass, reachLocalMass []float64,
	channelStore, storedMass float64,
	deltaT float64,
	loadDownstream []float64) (float64, float64) {
	n := len(upstreamMass)

	for i := 0; i < n; i++ {
		// reachLocalMass carries the bank eroded coarse sediment, which is added to the
		// catchment (lateral) and upstream supply.

		dailyCoarseSedDeposited_Kg := 0.0
		totalDailyConstituentMass := 0.0

		incomingMass := upstreamMass[i] + lateralMass[i] + reachLocalMass[i]
		incomingMass *= deltaT
		totalDailyConstituentMass = storedMass + incomingMass

		// As in Source, all coarse sediment is deposited to the channel store and none passes
		// downstream. (Source notes the fine sediment deposition model could be used instead.)
		dailyCoarseSedDeposited_Kg = totalDailyConstituentMass
		channelStore += dailyCoarseSedDeposited_Kg
		totalDailyConstituentMass = 0

		storedMass = 0.0

		loadDownstream[i] = totalDailyConstituentMass
	}
	return channelStore, storedMass
}
