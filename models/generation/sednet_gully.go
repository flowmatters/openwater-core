package generation

import (
	"math"

	"github.com/flowmatters/openwater-core/conv/units"
)

/*OW-SPEC
DynamicSednetGully:
	symbol: GO
	inputs:
		quickflow: m^3.s^-1
		year: year
		AnnualRunoff: 'mm.yr^-1'
		annualLoad: ''
	states:
	parameters:
		YearDisturbance: ''
		GullyEndYear: ''
		Area: m^2
		averageGullyActivityFactor: '[0,3]'
		GullyAnnualAverageSedimentSupply: 't.yr^-1'
		GullyPercentFine: 'Average clay + silt percentage of gully material'
		managementPracticeFactor: ''
		longtermRunoffFactor: ''
		dailyRunoffPowerFactor: ''
		sdrFine: ''
		sdrCoarse: ''
		timeStepInSeconds: '[0,100000000]s Duration of timestep in seconds, default=86400'
	outputs:
		fineLoad: kg
		coarseLoad: kg
		generatedFine: kg
		generatedCoarse: kg
	implementation:
		function: sednetGullyOrig
		type: scalar
		lang: go
		outputs: params
	init:
		zero: true
	tags:
		constituent generation
		sediment
		gully
*/

type gullyExportFn func(float64, float64, float64, float64, float64, float64, float64, float64, float64, float64) (float64, float64)

// sednetGully is a port of SedNet_Gully_Model.runTimeStep from the Dynamic SedNet
// plugin. calc computes the daily fine and coarse loads (kg) for each gully model type.
func sednetGully(quickflow, year, annualRunoff_ts, annualLoad_ts []float64,
	yearDisturbance, gullyEndYear, area, averageGullyActivityFactor,
	annualAverageSedimentSupply, percentFine,
	managementPracticeFactor, longtermRunoffFactor, dailyRunoffPowerFactor,
	sdrFine, sdrCoarse, timestepInSeconds float64,
	fineLoad, coarseLoad, generatedFine, generatedCoarse []float64, calc gullyExportFn) {
	n := len(quickflow)
	propFine := percentFine / 100

	for day := 0; day < n; day++ {
		yr := year[day]
		annualLoad := annualLoad_ts[day]
		annualRunoff := annualRunoff_ts[day]

		runoffRate := quickflow[day]
		if yr < yearDisturbance {
			fineLoad[day] = 0
			coarseLoad[day] = 0
			continue
		}
		activityFactor := 1.0

		if yr > gullyEndYear {
			activityFactor = averageGullyActivityFactor
		}

		const MIN_RUNOFF_THRESHOLD = 1e-8                           // m3/s — below Source's minimum non-zero quickflow
		if runoffRate < MIN_RUNOFF_THRESHOLD || annualRunoff == 0 { //|| annualAverageSedimentSupply == 0 {
			fineLoad[day] = 0
			coarseLoad[day] = 0
			continue
		}

		generated_gully_load_kg_fine, generated_gully_load_kg_coarse := calc(runoffRate, annualRunoff, area, propFine, activityFactor, managementPracticeFactor,
			annualLoad, annualAverageSedimentSupply, longtermRunoffFactor, dailyRunoffPowerFactor)

		generated_gully_load_kg_fine = generated_gully_load_kg_fine / timestepInSeconds
		generated_gully_load_kg_coarse = generated_gully_load_kg_coarse / timestepInSeconds

		fineLoad[day] = generated_gully_load_kg_fine * (sdrFine * 0.01)
		coarseLoad[day] = generated_gully_load_kg_coarse * (sdrCoarse * 0.01)
		generatedFine[day] = generated_gully_load_kg_fine
		generatedCoarse[day] = generated_gully_load_kg_coarse
	}
}

func sednetGullyOrig(quickflow, year, annualRunoff, annualLoad []float64,
	yearDisturbance, gullyEndYear, area, averageGullyActivityFactor,
	annualAverageSedimentSupply, percentFine,
	managementPracticeFactor, longtermRunoffFactor, dailyRunoffPowerFactor,
	sdrFine, sdrCoarse, timestepInSeconds float64,
	fineLoad, coarseLoad, generatedFine, generatedCoarse []float64) {
	sednetGully(quickflow, year, annualRunoff, annualLoad,
		yearDisturbance, gullyEndYear, area, averageGullyActivityFactor,
		annualAverageSedimentSupply, percentFine,
		managementPracticeFactor, longtermRunoffFactor, dailyRunoffPowerFactor,
		sdrFine, sdrCoarse, timestepInSeconds, fineLoad, coarseLoad, generatedFine, generatedCoarse, gullyLoadOrig)
}

// gullyLoadOrig is the original (non-DERM) branch of SedNet_Gully_Model.runTimeStep.
func gullyLoadOrig(dailyRunoff, annualRunoff, area, propFine, activityFactor, managementPracticeFactor, annualLoad, annualSupply,
	longTermRunoffFactor, dailyRunoffPowerfactor float64) (float64, float64) {
	// Scott's simplified factor to break the annual load into daily loads
	annualToDailyAdjustmentFactor := 1 / 365.25

	thisYearsSedimentSupply := annualSupply

	dailyRunoffFactor := 1.0
	// Avoid NaNs in models that lack the long-term flow analysis
	if longTermRunoffFactor > 0 {
		if dailyRunoffPowerfactor <= 0 {
			dailyRunoffPowerfactor = 1
		}

		// Scott's power-based event-to-annual adjustment. Flows are in m^3/s.
		dailyRunoffFactor = math.Pow(dailyRunoff, dailyRunoffPowerfactor) / longTermRunoffFactor
	}

	Gully_Daily_Load_kg_Fine := annualToDailyAdjustmentFactor * dailyRunoffFactor * propFine * activityFactor * managementPracticeFactor * thisYearsSedimentSupply * units.TONNES_TO_KG

	Gully_Daily_Load_kg_Coarse := annualToDailyAdjustmentFactor * dailyRunoffFactor * (1 - propFine) * thisYearsSedimentSupply * managementPracticeFactor * units.TONNES_TO_KG

	return Gully_Daily_Load_kg_Fine, Gully_Daily_Load_kg_Coarse
}
