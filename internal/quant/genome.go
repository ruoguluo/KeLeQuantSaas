package quant

// Chromosome holds the tunable parameters for the strategy.
type Chromosome struct {
	WRevert                 float64 `json:"w_revert"`
	WMomentum               float64 `json:"w_momentum"`
	WVol                    float64 `json:"w_vol"`
	EMARevert               int     `json:"ema_revert"`
	StdPeriod               int     `json:"std_period"`
	EMAShort                int     `json:"ema_short"`
	EMALong                 int     `json:"ema_long"`
	SigmaFloor              float64 `json:"sigma_floor"`
	Beta                    float64 `json:"beta"`
	Gamma                   float64 `json:"gamma"`
	MonthlyDeployPct        float64 `json:"monthly_deploy_pct"`
	DeviationMultiplier     float64 `json:"deviation_multiplier"`
	ReleaseProfitMultiplier float64 `json:"release_profit_multiplier"`
	ReleaseMaxPct           float64 `json:"release_max_pct"`
	MicroReservePct         float64 `json:"micro_reserve_pct"`
}

// GeneBounds defines a min/max range for a float64 gene.
type GeneBounds struct {
	Min float64
	Max float64
}

// HardBounds maps float64 gene names to their allowed ranges.
var HardBounds = map[string]GeneBounds{
	"WRevert":                 {Min: 0, Max: 2},
	"WMomentum":               {Min: 0, Max: 2},
	"WVol":                    {Min: -2, Max: 0},
	"SigmaFloor":              {Min: 0.001, Max: 0.05},
	"Beta":                    {Min: 0.1, Max: 5.0},
	"Gamma":                   {Min: 0.0, Max: 1.0},
	"MonthlyDeployPct":        {Min: 0.01, Max: 0.50},
	"DeviationMultiplier":     {Min: 0.5, Max: 3.0},
	"ReleaseProfitMultiplier": {Min: 1.0, Max: 5.0},
	"ReleaseMaxPct":           {Min: 0.01, Max: 0.50},
	"MicroReservePct":         {Min: 0.0, Max: 0.50},
}

// IntBounds maps int gene names to their allowed ranges.
var IntBounds = map[string][2]int{
	"EMARevert": {5, 100},
	"StdPeriod": {5, 100},
	"EMAShort":  {3, 50},
	"EMALong":   {10, 200},
}

// clampInt clamps an int to [lo, hi].
func clampInt(val, lo, hi int) int {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// ClampChromosome clamps all fields to their valid ranges
// and enforces EMAShort < EMALong.
func ClampChromosome(c Chromosome) Chromosome {
	// Float64 fields
	c.WRevert = ClipFloat64(c.WRevert, HardBounds["WRevert"].Min, HardBounds["WRevert"].Max)
	c.WMomentum = ClipFloat64(c.WMomentum, HardBounds["WMomentum"].Min, HardBounds["WMomentum"].Max)
	c.WVol = ClipFloat64(c.WVol, HardBounds["WVol"].Min, HardBounds["WVol"].Max)
	c.SigmaFloor = ClipFloat64(c.SigmaFloor, HardBounds["SigmaFloor"].Min, HardBounds["SigmaFloor"].Max)
	c.Beta = ClipFloat64(c.Beta, HardBounds["Beta"].Min, HardBounds["Beta"].Max)
	c.Gamma = ClipFloat64(c.Gamma, HardBounds["Gamma"].Min, HardBounds["Gamma"].Max)
	c.MonthlyDeployPct = ClipFloat64(c.MonthlyDeployPct, HardBounds["MonthlyDeployPct"].Min, HardBounds["MonthlyDeployPct"].Max)
	c.DeviationMultiplier = ClipFloat64(c.DeviationMultiplier, HardBounds["DeviationMultiplier"].Min, HardBounds["DeviationMultiplier"].Max)
	c.ReleaseProfitMultiplier = ClipFloat64(c.ReleaseProfitMultiplier, HardBounds["ReleaseProfitMultiplier"].Min, HardBounds["ReleaseProfitMultiplier"].Max)
	c.ReleaseMaxPct = ClipFloat64(c.ReleaseMaxPct, HardBounds["ReleaseMaxPct"].Min, HardBounds["ReleaseMaxPct"].Max)
	c.MicroReservePct = ClipFloat64(c.MicroReservePct, HardBounds["MicroReservePct"].Min, HardBounds["MicroReservePct"].Max)

	// Int fields
	c.EMARevert = clampInt(c.EMARevert, IntBounds["EMARevert"][0], IntBounds["EMARevert"][1])
	c.StdPeriod = clampInt(c.StdPeriod, IntBounds["StdPeriod"][0], IntBounds["StdPeriod"][1])
	c.EMAShort = clampInt(c.EMAShort, IntBounds["EMAShort"][0], IntBounds["EMAShort"][1])
	c.EMALong = clampInt(c.EMALong, IntBounds["EMALong"][0], IntBounds["EMALong"][1])

	// Constraint: EMAShort must be < EMALong
	if c.EMAShort >= c.EMALong {
		c.EMAShort = c.EMALong - 1
		if c.EMAShort < IntBounds["EMAShort"][0] {
			c.EMAShort = IntBounds["EMAShort"][0]
			c.EMALong = c.EMAShort + 1
		}
	}

	return c
}

// DefaultSeedChromosome is the starting chromosome for optimization.
var DefaultSeedChromosome = Chromosome{
	WRevert:                 0.5,
	WMomentum:               0.3,
	WVol:                    -0.2,
	EMARevert:               21,
	StdPeriod:               20,
	EMAShort:                9,
	EMALong:                 26,
	SigmaFloor:              0.005,
	Beta:                    1.0,
	Gamma:                   0.5,
	MonthlyDeployPct:        0.10,
	DeviationMultiplier:     1.5,
	ReleaseProfitMultiplier: 2.0,
	ReleaseMaxPct:           0.10,
	MicroReservePct:         0.05,
}

// SpawnPoint defines the initial portfolio and capital.
type SpawnPoint struct {
	InitialUSDT     float64
	InitialDeadBTC  float64
	InitialFloatBTC float64
	ColdSealedBTC   float64
	StartTimestamp  int64
}

// DefaultSpawnPoint is the starting portfolio for backtests.
var DefaultSpawnPoint = SpawnPoint{
	InitialUSDT:     10000.0,
	InitialDeadBTC:  0.0,
	InitialFloatBTC: 0.0,
	ColdSealedBTC:   0.0,
	StartTimestamp:  0,
}
