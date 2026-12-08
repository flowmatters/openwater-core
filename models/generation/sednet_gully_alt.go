package generation

import (
	"github.com/flowmatters/openwater-core/conv/units"
)

/*OW-SPEC
DynamicSednetGullyAlt:
	symbol: GD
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
		function: sednetGullyDerm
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

func sednetGullyDerm(quickflow, year, annualRunoff, annualLoad []float64,
	yearDisturbance, gullyEndYear, area, averageGullyActivityFactor,
	annualAverageSedimentSupply, percentFine,
	managementPracticeFactor, longtermRunoffFactor, dailyRunoffPowerFactor,
	sdrFine, sdrCoarse, timeStepInSeconds float64,
	fineLoad, coarseLoad, generatedFine, generatedCoarse []float64) {
	sednetGully(quickflow, year, annualRunoff, annualLoad,
		yearDisturbance, gullyEndYear, area, averageGullyActivityFactor,
		annualAverageSedimentSupply, percentFine,
		managementPracticeFactor, longtermRunoffFactor, dailyRunoffPowerFactor,
		sdrFine, sdrCoarse, timeStepInSeconds, fineLoad, coarseLoad, generatedFine, generatedCoarse, gullyLoadDerm)
}

// gullyLoadDerm is the DERM / DERMRATIO branch of SedNet_Gully_Model.runTimeStep:
// the annual load is distributed by daily runoff depth as a fraction of annual runoff.
func gullyLoadDerm(runoffRate, annualRunoff, area, propFine, activityFactor, managementPracticeFactor, annualLoad, annualSupply,
	longTermRunoffFactor, dailyRunoffPowerfactor float64) (float64, float64) {
	// annualLoad already includes the yearly proportion (which may be non-linear)
	// and the adjustment for this year's runoff relative to average annual runoff,
	// both applied during parameterisation.
	dailyRunoffDepth := (runoffRate / area) * units.METRES_TO_MILLIMETRES * units.SECONDS_PER_DAY
	annualSupplyAfterManagement := managementPracticeFactor * annualLoad
	Gully_Daily_Load_kg_Fine := (dailyRunoffDepth / annualRunoff) * propFine * activityFactor * annualSupplyAfterManagement

	Gully_Daily_Load_kg_Coarse := (dailyRunoffDepth / annualRunoff) * (1 - propFine) * annualSupplyAfterManagement

	return Gully_Daily_Load_kg_Fine, Gully_Daily_Load_kg_Coarse
}
