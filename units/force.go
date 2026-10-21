package units

// bunForce is the base unit name for force
const bunForce = "Newton"

// forceFamily represents the collection of units of force
var forceFamily = &Family{
	baseUnitName: bunForce,
	description:  "unit of force",
	name:         Force,
}

// ForceNames maps names to units of force
//
// Note that the SI unit of weight is the kilogram not the gram. I have used
// the gram so as to avoid having to divide all the multiples by 1000 or else
// having all the multiples offset by one
var forceNames = map[string]Unit{
	bunForce: {
		0, 0, 1,
		forceFamily,
		"Newton", bunForce, "Newtons",
		"an SI and metric measure of force.",
		[]Tag{TagSI, TagMetric},
		map[string]string{
			"N":       "",
			"Newtons": "plural",
		},
		"", "",
	},
	"dyne": {
		0, 0, 1e-5,
		forceFamily,
		"dyn", "dyne", "dynes",
		"a metric measure of force from the CGS system.",
		[]Tag{TagMetric},
		map[string]string{
			"dyn":   "",
			"dynes": "plural",
		},
		"", "",
	},
	"kilogram-force": {
		0, 0, stdGravity,
		forceFamily,
		"kgf", "kilogram-force", "kilograms-force",
		"a deprecated metric measure of force." +
			" The force exerted by standard gravity on" +
			" one kilogram of mass." +
			" It is sometimes used for expressing aircraft weight," +
			" jet thrust, bicycle spoke tension and torque",
		[]Tag{TagMetric},
		map[string]string{
			"kgf":             "",
			"kilograms-force": "plural",
			"kilopond":        "alternative",
			"kiloponds":       "alternative, plural",
		},
		"", "",
	},
	"pound-force": {
		0, 0, stdGravity * poundToGram / 1000,
		forceFamily,
		"lbf", "pound-force", "pounds-force",
		"an Imperial measure of force." +
			" The force exerted by standard gravity on one pound of mass",
		[]Tag{TagImperial, TagUScustomary},
		map[string]string{
			"lbf":          "",
			"pounds-force": "plural",
		},
		"", "",
	},
	"poundal": {
		0, 0, poundToGram * footToMetre / 1000,
		forceFamily,
		"pdl", "poundal", "poundals",
		"an Absolute English measure of force introduced in 1877." +
			" The force required to accellerate one pound of mass by" +
			" one foot per second squared.",
		[]Tag{TagHist},
		map[string]string{
			"pdl":      "",
			"poundals": "plural",
		},
		"", "",
	},
}
