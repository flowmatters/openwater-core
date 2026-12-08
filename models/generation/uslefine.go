package generation

import (
	"math"

	"github.com/flowmatters/openwater-core/conv/units"
)

/*OW-SPEC
USLEFineSedimentGeneration:
  symbol: UF
  inputs:
    quickflow: m^3.s^-1
		baseflow: m^3.s^-1
		rainfall: mm
		KLSC:
		KLSC_Fine:
		CovOrCFact:
		dayOfYear:
  states:
  parameters:
    S: '[0,5000]mm Mean Summer Rainfall'
    P: '[0,5000]mm Mean Annual Rainfall'
    RainThreshold: '[0,12.7]mm R Factor Rainfall Threshold'
		Alpha: ''
		Beta: '[0.1,10] Monthly EI30 Parameter'
		Eta: '[0.1,10] Monthly EI30 Parameter'
		A1: '[0.001,10] Alpha term 1'
		A2: '[0.001,10] Alpha term 2'
		A3: '[0.001,100] Alpha term 3'
		DWC: '[0.1,10000] Dry Weather Concentration'
		avK: ''
		avLS: ''
		avFines: ''
		area: '[0,]m^2 Modelled area'
		maxConc: '[0,10000]mg.L^-1 USLE Maximum Fine Sediment Allowable Runoff Concentration'
		usleHSDRFine: '[0,100]% Hillslope Fine Sediment Delivery Ratio'
		usleHSDRCoarse: '[0,100]% Hillslope Coarse Sediment Delivery Ratio'
		timeStepInSeconds: '[0,100000000]s Duration of timestep in seconds, default=86400'
	outputs:
		quickLoadFine: kg.s^-1
		slowLoadFine: kg.s^-1
		quickLoadCoarse: kg.s^-1
		slowLoadCoarse: kg.s^-1
		totalFineLoad: kg.s^-1
		totalCoarseLoad: kg.s^-1
		generatedLoadFine: kg
		generatedLoadCoarse: kg
	implementation:
		function: usleFine
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
	tags:
		constituent generation
		sediment
*/

// usleFine is a port of SedNet_USLE_Fine_Model.runTimeStep from the Dynamic
// SedNet plugin. Fine USLE load goes to quickflow; slowflow carries the dry
// weather concentration load.
func usleFine(quickflow, slowflow, rainfall, klsc, klscFine, covOrCFact, dayOfYear []float64,
	s, p, rainThreshold, alpha, beta, eta,
	a1, a2, a3, dwc, avK, avLS, avFines, area, maxConc,
	usleHSDRFine, usleHSDRCoarse, timeStepInSeconds float64,
	quickLoadFine, slowLoadFine,
	quickLoadCoarse, slowLoadCoarse,
	totalFineLoad, totalCoarseLoad, generatedLoadFine,
	generatedLoadCoarse []float64) {
	n := len(quickflow)

	for day := 0; day < n; day++ {
		doy := dayOfYear[day]
		rain := rainfall[day]
		qf := quickflow[day]
		sf := slowflow[day]
		cFactor := covOrCFact[day]

		loadS := dwc * sf * units.MG_PER_LITRE_TO_KG_PER_M3

		loadQ := 0.0

		theKLSCval := klsc[day]
		theKLSCClayval := klscFine[day]
		useAvModel := false
		// Use FU-averaged K, LS and fines in place of the KLSC inputs if needed
		if useAvModel {
			theKLSCval = avK * avLS * cFactor
			theKLSCClayval = theKLSCval * (avFines / 100)
		}

		// Scanlan time-of-year term, as used in GRASP. GRASP uses DoY + 30 to peak
		// in mid December; this implementation peaks in mid January.
		// Scanlan et al. 1996. Run-off and soil movement on mid-slopes... Rangeland Journal.
		scanlon_ToY_Term := math.Cos(2 * math.Pi * (doy - 15) / 365)

		// R is calculated whenever rainfall exceeds the threshold, regardless of runoff.
		R := 0.
		if rain > rainThreshold {

			R = alpha * (1 + eta*scanlon_ToY_Term) * math.Pow(rain, beta)
		}

		USLE_soilEroded_Tons_per_Ha_per_Day_Total := R * theKLSCval

		// No cap on the eroded load here. Source dropped its 'max load' cap in
		// May 2016 in favour of the fine-sediment concentration cap applied below
		// (pre-delivery).
		USLE_soilEroded_Tons_per_Ha_per_Day_Fine := R * theKLSCClayval
		USLE_soilEroded_Tons_per_Ha_per_Day_Coarse := USLE_soilEroded_Tons_per_Ha_per_Day_Total - USLE_soilEroded_Tons_per_Ha_per_Day_Fine

		// Rates after the concentration cap; the uncapped USLE values are kept for checking
		theRateForAssignmentTotal := USLE_soilEroded_Tons_per_Ha_per_Day_Total
		theRateForAssignmentFine := USLE_soilEroded_Tons_per_Ha_per_Day_Fine
		theRateForAssignmentCoarse := USLE_soilEroded_Tons_per_Ha_per_Day_Coarse

		USLE_Daily_Load_kg_Fine := 0.
		USLE_Daily_Load_kg_Coarse := 0.

		USLE_Daily_Load_kg_after_HSDR_applied_Fine := 0.
		USLE_Daily_Load_kg_after_HSDR_applied_Coarse := 0.

		// Loads are only generated on event days (quickflow and erosion both positive)
		if qf > 0 && USLE_soilEroded_Tons_per_Ha_per_Day_Total > 0 {

			// Cap the fine sediment concentration in quickflow at maxConc. This is a
			// fudge for large loads on small flows, which can happen because sediment
			// generation is driven by rainfall rather than runoff.
			currentFineSedMassKg := USLE_soilEroded_Tons_per_Ha_per_Day_Fine * area * units.SQUARE_METRES_TO_HECTARES * units.TONNES_TO_KG

			Sediment_Conc_mg_per_L_Fine := (currentFineSedMassKg * units.KG_TO_MILLIGRAM) / (qf * units.CUBIC_METRES_PER_SECOND_TO_MEGA_LITRES_PER_DAY * units.MEGA_LITRES_TO_LITRES)
			if Sediment_Conc_mg_per_L_Fine > maxConc {
				allowedFineSedMassKg := maxConc * (qf * units.CUBIC_METRES_PER_SECOND_TO_MEGA_LITRES_PER_DAY * units.MEGA_LITRES_TO_LITRES) / units.KG_TO_MILLIGRAM

				concPropAdj := allowedFineSedMassKg / currentFineSedMassKg

				theRateForAssignmentTotal *= concPropAdj
				theRateForAssignmentFine *= concPropAdj
				theRateForAssignmentCoarse *= concPropAdj

			}

			USLE_Daily_Load_kg_Fine = theRateForAssignmentFine * area * units.SQUARE_METRES_TO_HECTARES * units.TONNES_TO_KG
			USLE_Daily_Load_kg_Coarse = theRateForAssignmentCoarse * area * units.SQUARE_METRES_TO_HECTARES * units.TONNES_TO_KG

			USLE_Daily_Load_kg_after_HSDR_applied_Fine = USLE_Daily_Load_kg_Fine * (usleHSDRFine * 0.01)
			USLE_Daily_Load_kg_after_HSDR_applied_Coarse = USLE_Daily_Load_kg_Coarse * (usleHSDRCoarse * 0.01)

			loadQ = USLE_Daily_Load_kg_after_HSDR_applied_Fine / timeStepInSeconds
		} else {
			loadQ = 0
		}

		quickLoadFine[day] = loadQ
		slowLoadFine[day] = loadS
		totalFineLoad[day] = loadQ + loadS

		coarseQuick := USLE_Daily_Load_kg_after_HSDR_applied_Coarse / timeStepInSeconds
		quickLoadCoarse[day] = coarseQuick
		slowLoadCoarse[day] = 0.0 // Coarse sediment comes from events only (no dry weather load).
		totalCoarseLoad[day] = coarseQuick + 0.0
		generatedLoadFine[day] = USLE_Daily_Load_kg_Fine / timeStepInSeconds
		generatedLoadCoarse[day] = USLE_Daily_Load_kg_Coarse / timeStepInSeconds
	}
}
