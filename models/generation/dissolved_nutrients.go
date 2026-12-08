package generation

import (
	"github.com/flowmatters/openwater-core/conv/units"
)

/*
OW-SPEC
SednetDissolvedNutrientGeneration:
	  symbol: Dn

	  inputs:
			quickflow: m^3.s^-1
			slowflow: m^3.s^-1
	  states:
		parameters:
			dissConst_EMC: mg.L^-1
			dissConst_DWC: mg.L^-1
		outputs:
			quickflowConstituent: kg.s^-1
			slowflowConstituent: kg.s^-1
			totalLoad: kg.s^-1
		implementation:
			function: dissolvedNutrients
			type: scalar
			lang: go
			outputs: params
		init:
		  zero: true
		tags:
			nutrients
*/
func dissolvedNutrients(quickflow, slowflow []float64,
	dissConst_EMC, dissConst_DWC float64,
	quickflowConstituent, slowflowConstituent, totalLoad []float64) {
	// Loads are calculated per day, then converted to kg/s for output
	n := len(quickflow)

	for day := 0; day < n; day++ {

		DailyConstituent_EMC_mgL := dissConst_EMC

		cumecs_to_lpd := float64(units.SECONDS_PER_DAY) * units.CUBIC_METRES_TO_LITRES
		Quickflow_Litres := quickflow[day] * cumecs_to_lpd
		Slowflow_Litres := slowflow[day] * cumecs_to_lpd

		dissolvedConstituent_Quickflow_Load_kg := DailyConstituent_EMC_mgL * Quickflow_Litres * units.MILLIGRAM_TO_KG
		dissolvedConstituent_Slowflow_Load_kg := dissConst_DWC * Slowflow_Litres * units.MILLIGRAM_TO_KG

		quickflowConstituent[day] = dissolvedConstituent_Quickflow_Load_kg / units.SECONDS_PER_DAY
		slowflowConstituent[day] = dissolvedConstituent_Slowflow_Load_kg / units.SECONDS_PER_DAY
		totalLoad[day] = (dissolvedConstituent_Quickflow_Load_kg + dissolvedConstituent_Slowflow_Load_kg) / units.SECONDS_PER_DAY
	}
}
