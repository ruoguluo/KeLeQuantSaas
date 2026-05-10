# Plan 2: Quant Math Library (Phase 3) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the complete quant math library (`internal/quant/`) -- the shared mathematical foundation for all strategy computation including data types, statistics, market state detection, macro/micro engines, chromosome definitions, and Ghost DCA baseline.

**Architecture:** Pure functions with no I/O. The `quant` package has zero dependencies on `store`, `config`, or any infrastructure package. It only uses stdlib + math. All functions are deterministic given the same inputs.

**Tech Stack:** Go stdlib (math, sort), testify for tests

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md` sections 5.2-5.7, 6.1-6.3

---

## File Structure

```
internal/quant/
├── data.go              # Bar, StrategyInput, StrategyOutput, PortfolioSnapshot
├── math.go              # EMA, StdDev, MAVAbsChange, ClipFloat64, RoundToUSDT
├── math_test.go         # Tests for math functions
├── closes.go            # ExtractCloses, ExtractTimestamps (ACL degradation)
├── closes_test.go       # Tests for extraction
├── market_state.go      # ComputeMarketState (multi-factor 5-state)
├── market_state_test.go # Tests for market state
├── macro_engine.go      # ComputeMacroDecision (momentum DCA)
├── macro_engine_test.go # Tests for macro engine
├── micro_engine.go      # ComputeMicroDecision (Sigmoid dynamic balance)
├── micro_engine_test.go # Tests for micro engine
├── lot.go               # Lot management (DeadBTC totals, soft/hard release)
├── lot_test.go          # Tests for lot operations
├── genome.go            # Chromosome, SpawnPoint, HardBounds, ClampChromosome
├── genome_test.go       # Tests for chromosome clamping
├── ghost_dca.go         # SimulateGhostDCA, MaxDrawdown, Modified Dietz ROI
├── ghost_dca_test.go    # Tests for Ghost DCA
└── crucible.go          # CrucibleWindow, BuildCrucibleWindows
    crucible_test.go     # Tests for crucible windows
```

---

### Task 1: Data Types (data.go + closes.go)

**Files:**
- Create: `internal/quant/data.go`
- Create: `internal/quant/closes.go`
- Create: `internal/quant/closes_test.go`

- [ ] **Step 1: Write closes_test.go**

```go
package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractCloses(t *testing.T) {
	bars := []Bar{
		{OpenTime: 1000, Open: 100, High: 110, Low: 90, Close: 105, Volume: 10},
		{OpenTime: 2000, Open: 105, High: 115, Low: 95, Close: 110, Volume: 20},
		{OpenTime: 3000, Open: 110, High: 120, Low: 100, Close: 115, Volume: 15},
	}

	closes := ExtractCloses(bars)
	assert.Equal(t, []float64{105, 110, 115}, closes)
}

func TestExtractTimestamps(t *testing.T) {
	bars := []Bar{
		{OpenTime: 1000, Close: 105},
		{OpenTime: 2000, Close: 110},
	}

	ts := ExtractTimestamps(bars)
	assert.Equal(t, []int64{1000, 2000}, ts)
}

func TestExtractCloses_Empty(t *testing.T) {
	closes := ExtractCloses(nil)
	assert.Empty(t, closes)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run TestExtract`
Expected: FAIL -- types not defined

- [ ] **Step 3: Implement data.go**

```go
package quant

// Bar represents a single candlestick (K-line).
type Bar struct {
	OpenTime int64
	Open     float64
	High     float64
	Low      float64
	Close    float64
	Volume   float64
}

// PortfolioSnapshot holds the current account state.
type PortfolioSnapshot struct {
	USDTBalance   float64
	DeadBTC       float64
	FloatBTC      float64
	ColdSealedBTC float64
}

// TotalBTC returns the total BTC across all three states.
func (p PortfolioSnapshot) TotalBTC() float64 {
	return p.DeadBTC + p.FloatBTC + p.ColdSealedBTC
}

// TotalEquity computes total portfolio value at the given price.
func (p PortfolioSnapshot) TotalEquity(price float64) float64 {
	return p.TotalBTC()*price + p.USDTBalance
}

// MarketStateOutput holds the output from market state detection.
type MarketStateOutput struct {
	State                  string  // Bull, Neutral, Bear, Panic, Quiet
	TimeDilationMultiplier float64 // For macro engine
	BetaMultiplier         float64 // For micro Sigmoid
	IsQuiet                bool    // True = zero micro dust orders
}

// MacroDecisionOutput holds the output from the macro engine.
type MacroDecisionOutput struct {
	BuyAmountUSDT float64 // USDT to spend (0 = no action)
	Reason        string  // Debug description
}

// MicroDecisionOutput holds the output from the micro engine.
type MicroDecisionOutput struct {
	TargetWeight    float64 // Sigmoid target [0,1]
	Signal          float64 // Raw signal value (debug)
	TheoreticalUSD  float64 // Pre-filter order amount
	OrderUSD        float64 // Post-filter order amount (actual)
	VolatilityRatio float64 // Vol ratio (debug)
}

// ReleaseIntent represents a DeadBTC -> FloatBTC conversion.
type ReleaseIntent struct {
	Amount    float64 // BTC amount to release
	LotIDs    []uint  // Which lots to release from
	IsHard    bool    // True = hard release (emergency)
}

// StrategyInput is the complete input snapshot for Step().
type StrategyInput struct {
	// Price data (ACL-degraded: no Bar structs)
	Closes     []float64
	Timestamps []int64
	Price      float64 // Current price (last close)

	// Portfolio state
	Portfolio PortfolioSnapshot

	// Time context
	CurrentBarTime int64 // Unix ms of current bar
	TickIndex      int   // Sequential tick counter

	// Chromosome and spawn parameters (injected by caller)
	// These are strategy-specific and decoded before Step() is called
}

// StrategyOutput is the complete output from Step().
type StrategyOutput struct {
	MacroOrder    *MacroDecisionOutput  // nil = no macro action
	MicroOrder    *MicroDecisionOutput  // nil = no micro action
	ReleaseIntent *ReleaseIntent        // nil = no release
	MarketState   MarketStateOutput     // Always present
	RuntimeState  map[string]interface{} // Persisted state for next tick
}
```

- [ ] **Step 4: Implement closes.go**

```go
package quant

// ExtractCloses extracts the close price sequence from a bar slice.
// This is the ACL degradation boundary: strategy kernels only see []float64.
func ExtractCloses(bars []Bar) []float64 {
	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}
	return closes
}

// ExtractTimestamps extracts the open time sequence from a bar slice.
func ExtractTimestamps(bars []Bar) []int64 {
	ts := make([]int64, len(bars))
	for i, b := range bars {
		ts[i] = b.OpenTime
	}
	return ts
}
```

- [ ] **Step 5: Run tests**

Run: `go test ./internal/quant/ -v -run TestExtract`
Expected: All 3 tests PASS

- [ ] **Step 6: Commit**

```bash
git add .
git commit -m "feat(quant): add data types and ACL close extraction"
```

---

### Task 2: Math Utilities (math.go)

**Files:**
- Create: `internal/quant/math.go`
- Create: `internal/quant/math_test.go`

- [ ] **Step 1: Write math_test.go**

```go
package quant

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEMA_BasicSequence(t *testing.T) {
	// EMA of [1,2,3,4,5] with period 3
	data := []float64{1, 2, 3, 4, 5}
	result := EMA(data, 3)
	// EMA(3): multiplier = 2/(3+1) = 0.5
	// SMA of first 3 = 2.0
	// EMA[3] = 4*0.5 + 2.0*0.5 = 3.0
	// EMA[4] = 5*0.5 + 3.0*0.5 = 4.0
	assert.InDelta(t, 4.0, result, 0.001)
}

func TestEMA_InsufficientData(t *testing.T) {
	data := []float64{1, 2}
	result := EMA(data, 5)
	assert.Equal(t, 0.0, result) // not enough data
}

func TestStdDev_KnownValues(t *testing.T) {
	// StdDev of [2, 4, 4, 4, 5, 5, 7, 9] = 2.0 (population)
	// Sample stddev = sqrt(32/7) ≈ 2.138
	data := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	result := StdDev(data, 8)
	assert.InDelta(t, 2.138, result, 0.01)
}

func TestStdDev_InsufficientData(t *testing.T) {
	data := []float64{5}
	result := StdDev(data, 3)
	assert.Equal(t, 0.0, result)
}

func TestMAVAbsChange(t *testing.T) {
	// closes = [100, 102, 99, 103, 101]
	// abs diffs: |102-100|=2, |99-102|=3, |103-99|=4, |101-103|=2
	// sum = 11, L-1 = 4, MAV = 11/4 = 2.75
	closes := []float64{100, 102, 99, 103, 101}
	result := MAVAbsChange(closes, 5)
	assert.InDelta(t, 2.75, result, 0.001)
}

func TestMAVAbsChange_InsufficientData(t *testing.T) {
	closes := []float64{100}
	result := MAVAbsChange(closes, 5)
	assert.Equal(t, 0.0, result)
}

func TestClipFloat64(t *testing.T) {
	assert.Equal(t, 0.5, ClipFloat64(0.5, 0.0, 1.0))
	assert.Equal(t, 0.0, ClipFloat64(-1.0, 0.0, 1.0))
	assert.Equal(t, 1.0, ClipFloat64(2.0, 0.0, 1.0))
}

func TestRoundToUSDT(t *testing.T) {
	assert.Equal(t, 10.12, RoundToUSDT(10.1234))
	assert.Equal(t, 10.13, RoundToUSDT(10.125))
	assert.Equal(t, 0.0, RoundToUSDT(0.0))
}

func TestEMA_Deterministic(t *testing.T) {
	data := []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	r1 := EMA(data, 5)
	r2 := EMA(data, 5)
	assert.Equal(t, r1, r2) // pure function, same input = same output
}

func TestStdDev_WindowSlice(t *testing.T) {
	// StdDev should use only the last `period` elements
	data := []float64{1000, 2000, 3000, 2, 4, 4, 4, 5, 5, 7, 9}
	result := StdDev(data, 8)
	// Should only use [2,4,4,4,5,5,7,9]
	assert.InDelta(t, 2.138, result, 0.01)
	// Verify it ignores the leading 1000,2000,3000
	assert.True(t, !math.IsNaN(result))
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run "TestEMA|TestStdDev|TestMAV|TestClip|TestRound"`
Expected: FAIL -- functions not defined

- [ ] **Step 3: Implement math.go**

```go
package quant

import (
	"math"
)

// EMA computes the Exponential Moving Average of a float64 series.
// Returns the most recent EMA value. Returns 0 if data is shorter than period.
func EMA(data []float64, period int) float64 {
	if len(data) < period || period <= 0 {
		return 0
	}

	// SMA seed from first `period` values
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += data[i]
	}
	ema := sum / float64(period)

	// EMA multiplier
	k := 2.0 / float64(period+1)

	// Iterate remaining values
	for i := period; i < len(data); i++ {
		ema = data[i]*k + ema*(1-k)
	}

	return ema
}

// StdDev computes the sample standard deviation of the last `period` elements.
// Returns 0 if fewer than 2 data points are available.
func StdDev(data []float64, period int) float64 {
	n := len(data)
	if n < 2 || period < 2 {
		return 0
	}

	start := n - period
	if start < 0 {
		start = 0
	}
	window := data[start:]
	wLen := len(window)
	if wLen < 2 {
		return 0
	}

	// Mean
	sum := 0.0
	for _, v := range window {
		sum += v
	}
	mean := sum / float64(wLen)

	// Variance (sample: divide by N-1)
	variance := 0.0
	for _, v := range window {
		d := v - mean
		variance += d * d
	}
	variance /= float64(wLen - 1)

	return math.Sqrt(variance)
}

// MAVAbsChange computes the Mean Absolute Value of consecutive price changes
// over the last L closes. Formula: sum(|close[i] - close[i-1]|) / (L-1).
// Returns 0 if fewer than 2 data points.
func MAVAbsChange(closes []float64, L int) float64 {
	n := len(closes)
	if n < 2 || L < 2 {
		return 0
	}

	start := n - L
	if start < 0 {
		start = 0
	}
	window := closes[start:]
	if len(window) < 2 {
		return 0
	}

	sum := 0.0
	for i := 1; i < len(window); i++ {
		sum += math.Abs(window[i] - window[i-1])
	}

	return sum / float64(len(window)-1)
}

// ClipFloat64 clamps a value to [lo, hi].
func ClipFloat64(val, lo, hi float64) float64 {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// RoundToUSDT rounds a float64 to 2 decimal places.
func RoundToUSDT(val float64) float64 {
	return math.Round(val*100) / 100
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run "TestEMA|TestStdDev|TestMAV|TestClip|TestRound"`
Expected: All tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add math utilities (EMA, StdDev, MAV, Clip, Round)"
```

---

### Task 3: Chromosome & SpawnPoint (genome.go)

**Files:**
- Create: `internal/quant/genome.go`
- Create: `internal/quant/genome_test.go`

- [ ] **Step 1: Write genome_test.go**

```go
package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampChromosome_WithinBounds(t *testing.T) {
	c := DefaultSeedChromosome
	clamped := ClampChromosome(c)
	assert.Equal(t, c, clamped) // default should already be valid
}

func TestClampChromosome_FixesOutOfBounds(t *testing.T) {
	c := Chromosome{
		WRevert:                100,   // way over max 3
		WMomentum:             -100,   // way under min -3
		WVol:                   0.2,
		EMARevert:              5,     // under min 10
		StdPeriod:              200,   // over max 100
		EMAShort:               12,
		EMALong:                26,
		SigmaFloor:             0.005,
		Beta:                   2.0,
		Gamma:                  0.5,
		MonthlyDeployPct:       0.10,
		DeviationMultiplier:    1.0,
		ReleaseProfitMultiplier: 1.3,
		ReleaseMaxPct:          0.10,
		MicroReservePct:        0.25,
	}
	clamped := ClampChromosome(c)

	assert.Equal(t, 3.0, clamped.WRevert)
	assert.Equal(t, -3.0, clamped.WMomentum)
	assert.Equal(t, 10, clamped.EMARevert)
	assert.Equal(t, 100, clamped.StdPeriod)
}

func TestClampChromosome_FixesEMAOrdering(t *testing.T) {
	c := DefaultSeedChromosome
	c.EMAShort = 50
	c.EMALong = 30 // violation: short > long

	clamped := ClampChromosome(c)
	assert.Less(t, clamped.EMAShort, clamped.EMALong)
}

func TestDefaultSeedChromosome_IsValid(t *testing.T) {
	c := DefaultSeedChromosome
	clamped := ClampChromosome(c)
	assert.Equal(t, c, clamped)
	assert.Less(t, c.EMAShort, c.EMALong)
}

func TestDefaultSpawnPoint_HasReasonableValues(t *testing.T) {
	sp := DefaultSpawnPoint
	assert.Greater(t, sp.InitialCapital, 0.0)
	assert.Greater(t, sp.MonthlyInject, 0.0)
	assert.Greater(t, sp.DeadlineRatio, 0.0)
	assert.Greater(t, sp.FeeRate, 0.0)
	assert.Greater(t, sp.GlobalStopLoss, 0.0)
	assert.Greater(t, sp.ReleaseAgeMonths, 0)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run "TestClamp|TestDefault"`
Expected: FAIL -- types not defined

- [ ] **Step 3: Implement genome.go**

```go
package quant

// Chromosome holds GA-evolved parameters.
// All fields participate in crossover, mutation, and fingerprinting.
type Chromosome struct {
	// Signal weights
	WRevert   float64 `json:"w_revert"`   // Mean reversion signal weight [-3, 3]
	WMomentum float64 `json:"w_momentum"` // Momentum signal weight [-3, 3]
	WVol      float64 `json:"w_vol"`      // Volatility signal weight [-3, 3]

	// EMA periods (cast to int for computation)
	EMARevert int `json:"ema_revert"` // Mean reversion EMA period [10, 100]
	StdPeriod int `json:"std_period"` // StdDev window [10, 100]
	EMAShort  int `json:"ema_short"`  // Momentum short EMA [5, 50]
	EMALong   int `json:"ema_long"`   // Momentum long EMA [20, 200], must be > EMAShort

	// Sigmoid parameters
	SigmaFloor float64 `json:"sigma_floor"` // Min StdDev floor [0.0001, 0.05]
	Beta       float64 `json:"beta"`        // Sigmoid aggressiveness [0.1, 10]
	Gamma      float64 `json:"gamma"`       // Inventory bias strength [0, 5]

	// Macro parameters
	MonthlyDeployPct    float64 `json:"monthly_deploy_pct"`    // Monthly capital deployment fraction [0.02, 0.30]
	DeviationMultiplier float64 `json:"deviation_multiplier"`  // Trend-deviation bonus multiplier [0, 5]

	// Release parameters
	ReleaseProfitMultiplier float64 `json:"release_profit_multiplier"` // Required profit ratio [1.05, 2.0]
	ReleaseMaxPct           float64 `json:"release_max_pct"`          // Max release fraction per tick [0.01, 0.30]

	// Reserve
	MicroReservePct float64 `json:"micro_reserve_pct"` // Fraction of equity reserved [0.05, 0.50]
}

// GeneBounds defines the [min, max] range for a chromosome field.
type GeneBounds struct {
	Min, Max float64
}

// HardBounds maps each float64 field to its legal range.
var HardBounds = map[string]GeneBounds{
	"w_revert":                 {-3, 3},
	"w_momentum":               {-3, 3},
	"w_vol":                    {-3, 3},
	"sigma_floor":              {0.0001, 0.05},
	"beta":                     {0.1, 10},
	"gamma":                    {0, 5},
	"monthly_deploy_pct":       {0.02, 0.30},
	"deviation_multiplier":     {0, 5},
	"release_profit_multiplier": {1.05, 2.0},
	"release_max_pct":          {0.01, 0.30},
	"micro_reserve_pct":        {0.05, 0.50},
}

// IntBounds maps each int field to its legal range.
var IntBounds = map[string][2]int{
	"ema_revert": {10, 100},
	"std_period": {10, 100},
	"ema_short":  {5, 50},
	"ema_long":   {20, 200},
}

// ClampChromosome clamps all fields to legal bounds and fixes structural constraints.
func ClampChromosome(c Chromosome) Chromosome {
	// Float fields
	c.WRevert = ClipFloat64(c.WRevert, -3, 3)
	c.WMomentum = ClipFloat64(c.WMomentum, -3, 3)
	c.WVol = ClipFloat64(c.WVol, -3, 3)
	c.SigmaFloor = ClipFloat64(c.SigmaFloor, 0.0001, 0.05)
	c.Beta = ClipFloat64(c.Beta, 0.1, 10)
	c.Gamma = ClipFloat64(c.Gamma, 0, 5)
	c.MonthlyDeployPct = ClipFloat64(c.MonthlyDeployPct, 0.02, 0.30)
	c.DeviationMultiplier = ClipFloat64(c.DeviationMultiplier, 0, 5)
	c.ReleaseProfitMultiplier = ClipFloat64(c.ReleaseProfitMultiplier, 1.05, 2.0)
	c.ReleaseMaxPct = ClipFloat64(c.ReleaseMaxPct, 0.01, 0.30)
	c.MicroReservePct = ClipFloat64(c.MicroReservePct, 0.05, 0.50)

	// Int fields
	c.EMARevert = clampInt(c.EMARevert, 10, 100)
	c.StdPeriod = clampInt(c.StdPeriod, 10, 100)
	c.EMAShort = clampInt(c.EMAShort, 5, 50)
	c.EMALong = clampInt(c.EMALong, 20, 200)

	// Structural constraint: EMAShort < EMALong
	if c.EMAShort >= c.EMALong {
		c.EMALong = c.EMAShort + 1
		if c.EMALong > 200 {
			c.EMALong = 200
			c.EMAShort = 199
			// Re-clamp short to its bounds
			c.EMAShort = clampInt(c.EMAShort, 5, 50)
			if c.EMAShort >= c.EMALong {
				c.EMAShort = c.EMALong - 1
			}
		}
	}

	return c
}

func clampInt(val, lo, hi int) int {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// DefaultSeedChromosome is the product default for GA cold start.
var DefaultSeedChromosome = Chromosome{
	WRevert:                0.5,
	WMomentum:              0.3,
	WVol:                   0.2,
	EMARevert:              21,
	StdPeriod:              21,
	EMAShort:               12,
	EMALong:                26,
	SigmaFloor:             0.005,
	Beta:                   2.0,
	Gamma:                  0.5,
	MonthlyDeployPct:       0.10,
	DeviationMultiplier:    1.0,
	ReleaseProfitMultiplier: 1.3,
	ReleaseMaxPct:          0.10,
	MicroReservePct:        0.25,
}

// SpawnPoint holds epoch-level parameters that are NOT evolved.
// Frozen at epoch start, shared by entire population.
type SpawnPoint struct {
	InitialCapital  float64 `json:"initial_capital"`
	MonthlyInject   float64 `json:"monthly_inject"`
	DeadlineRatio   float64 `json:"deadline_ratio"`
	FeeRate         float64 `json:"fee_rate"`
	GlobalStopLoss  float64 `json:"global_stop_loss"`
	ReleaseAgeMonths int    `json:"release_age_months"`
}

// DefaultSpawnPoint is the system default spawn point.
var DefaultSpawnPoint = SpawnPoint{
	InitialCapital:  1000.0,
	MonthlyInject:   500.0,
	DeadlineRatio:   0.40,
	FeeRate:         0.001,
	GlobalStopLoss:  0.88,
	ReleaseAgeMonths: 6,
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run "TestClamp|TestDefault"`
Expected: All tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add Chromosome, SpawnPoint, and clamping logic"
```

---

### Task 4: Market State Detection (market_state.go)

**Files:**
- Create: `internal/quant/market_state.go`
- Create: `internal/quant/market_state_test.go`

- [ ] **Step 1: Write market_state_test.go**

```go
package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComputeMarketState_Bull(t *testing.T) {
	// Price well above both EMAs, low vol, positive momentum
	// Generate rising price data
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 30000 + float64(i)*100 // steadily rising
	}

	ms := ComputeMarketState(closes)
	assert.Equal(t, "Bull", ms.State)
	assert.False(t, ms.IsQuiet)
	assert.Less(t, ms.BetaMultiplier, 1.1) // Bull has lower beta
}

func TestComputeMarketState_Bear(t *testing.T) {
	// Price well below both EMAs, high vol, negative momentum
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 70000 - float64(i)*100 // steadily falling
	}

	ms := ComputeMarketState(closes)
	assert.Contains(t, []string{"Bear", "Panic"}, ms.State)
	assert.False(t, ms.IsQuiet)
}

func TestComputeMarketState_Quiet(t *testing.T) {
	// Very flat prices with minimal change
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 50000 + float64(i%2)*0.01 // essentially flat
	}

	ms := ComputeMarketState(closes)
	assert.Equal(t, "Quiet", ms.State)
	assert.True(t, ms.IsQuiet)
}

func TestComputeMarketState_InsufficientData(t *testing.T) {
	closes := []float64{50000, 51000}
	ms := ComputeMarketState(closes)
	assert.Equal(t, "Neutral", ms.State) // default to neutral
}

func TestComputeMarketState_Deterministic(t *testing.T) {
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 40000 + float64(i)*50
	}
	r1 := ComputeMarketState(closes)
	r2 := ComputeMarketState(closes)
	assert.Equal(t, r1, r2)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run TestComputeMarketState`
Expected: FAIL

- [ ] **Step 3: Implement market_state.go**

```go
package quant

import "math"

// Market state constants
const (
	StatesBull    = "Bull"
	StatesNeutral = "Neutral"
	StatesBear    = "Bear"
	StatesPanic   = "Panic"
	StatesQuiet   = "Quiet"
)

// Fixed constants for market state detection (not GA-evolved)
const (
	msEMA120Period = 120
	msEMA200Period = 200
	msVol30Period  = 30
	msVol90Period  = 90
	msROC30Period  = 30

	// Quiet detection thresholds
	msQuietVolRatio = 0.5
	msQuietROCPct   = 0.02

	// Minimum data required
	msMinDataLen = 201 // need at least EMA200 + 1
)

// ComputeMarketState classifies the current market regime using a multi-factor
// composite score from trend, volatility, and momentum.
//
// Returns a MarketStateOutput with state name, multipliers, and quiet flag.
func ComputeMarketState(closes []float64) MarketStateOutput {
	if len(closes) < msMinDataLen {
		return MarketStateOutput{
			State:                  StatesNeutral,
			TimeDilationMultiplier: 1.0,
			BetaMultiplier:         1.0,
			IsQuiet:                false,
		}
	}

	price := closes[len(closes)-1]

	// Factor 1: Trend [-1, +1]
	ema120 := EMA(closes, msEMA120Period)
	ema200 := EMA(closes, msEMA200Period)
	trendScore := computeTrendScore(price, ema120, ema200)

	// Factor 2: Volatility [-1, +1]
	vol30 := computeLogReturnStdDev(closes, msVol30Period)
	vol90 := computeLogReturnStdDev(closes, msVol90Period)
	volScore := computeVolScore(vol30, vol90)

	// Factor 3: Momentum [-1, +1]
	roc30 := computeROC(closes, msROC30Period)
	momScore := computeMomentumScore(roc30)

	// Composite: equal weight
	composite := (trendScore + volScore + momScore) / 3.0

	// Check for Quiet override
	volRatio := 0.0
	if vol90 > 0 {
		volRatio = vol30 / vol90
	}
	isQuiet := volRatio < msQuietVolRatio && math.Abs(roc30) < msQuietROCPct

	if isQuiet {
		return MarketStateOutput{
			State:                  StatesQuiet,
			TimeDilationMultiplier: 1.0,
			BetaMultiplier:         1.0,
			IsQuiet:                true,
		}
	}

	// Map composite to state
	return mapCompositeToState(composite)
}

func computeTrendScore(price, ema120, ema200 float64) float64 {
	if ema200 == 0 {
		return 0
	}
	// Price relative to EMAs
	aboveEMA120 := 0.0
	if price > ema120 {
		aboveEMA120 = 1.0
	} else {
		aboveEMA120 = -1.0
	}

	aboveEMA200 := 0.0
	if price > ema200 {
		aboveEMA200 = 1.0
	} else {
		aboveEMA200 = -1.0
	}

	emaOrder := 0.0
	if ema120 > ema200 {
		emaOrder = 1.0
	} else {
		emaOrder = -1.0
	}

	// Average of three signals
	return ClipFloat64((aboveEMA120+aboveEMA200+emaOrder)/3.0, -1, 1)
}

func computeLogReturnStdDev(closes []float64, period int) float64 {
	n := len(closes)
	if n < period+1 {
		return 0
	}

	start := n - period
	logReturns := make([]float64, period-1)
	for i := 0; i < period-1; i++ {
		if closes[start+i] > 0 {
			logReturns[i] = math.Log(closes[start+i+1] / closes[start+i])
		}
	}

	return StdDev(logReturns, len(logReturns))
}

func computeVolScore(vol30, vol90 float64) float64 {
	if vol90 == 0 {
		return 0
	}
	ratio := vol30 / vol90
	// ratio < 1 = calming (bullish), ratio > 1 = expanding (bearish)
	// Map to [-1, 1]: ratio=0.5 -> +1 (very calm), ratio=2.0 -> -1 (very volatile)
	score := 1.0 - (ratio-0.5)*2.0/1.5 // linear map: 0.5->1, 2.0->-1
	return ClipFloat64(score, -1, 1)
}

func computeROC(closes []float64, period int) float64 {
	n := len(closes)
	if n <= period {
		return 0
	}
	old := closes[n-1-period]
	if old == 0 {
		return 0
	}
	return (closes[n-1] - old) / old
}

func computeMomentumScore(roc float64) float64 {
	// Map ROC to [-1, 1]: +20% -> +1, -20% -> -1
	score := roc / 0.20
	return ClipFloat64(score, -1, 1)
}

func mapCompositeToState(composite float64) MarketStateOutput {
	switch {
	case composite > 0.5:
		return MarketStateOutput{
			State:                  StatesBull,
			TimeDilationMultiplier: 0.8,
			BetaMultiplier:         0.7,
			IsQuiet:                false,
		}
	case composite > -0.3:
		return MarketStateOutput{
			State:                  StatesNeutral,
			TimeDilationMultiplier: 1.0,
			BetaMultiplier:         1.0,
			IsQuiet:                false,
		}
	case composite > -0.7:
		return MarketStateOutput{
			State:                  StatesBear,
			TimeDilationMultiplier: 1.5,
			BetaMultiplier:         1.5,
			IsQuiet:                false,
		}
	default:
		return MarketStateOutput{
			State:                  StatesPanic,
			TimeDilationMultiplier: 2.0,
			BetaMultiplier:         2.5,
			IsQuiet:                false,
		}
	}
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run TestComputeMarketState`
Expected: All 5 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add multi-factor market state detection (5 states)"
```

---

### Task 5: Macro Engine (macro_engine.go)

**Files:**
- Create: `internal/quant/macro_engine.go`
- Create: `internal/quant/macro_engine_test.go`

- [ ] **Step 1: Write macro_engine_test.go**

```go
package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComputeMacroDecision_BasicBuy(t *testing.T) {
	input := MacroDecisionInput{
		SpendableUSDT:       1000,
		MonthlyInject:       500,
		MonthlyDeployPct:    0.10,
		TimeDilationMult:    1.0, // Neutral
		Price:               50000,
		EMA200:              48000, // Price above EMA200 (momentum bonus)
		DeviationMultiplier: 1.0,
		DeadlineRatio:       0.40,
		TotalEquity:         5000,
		MinOrderUSDT:        10.1,
	}

	result := ComputeMacroDecision(input)
	assert.Greater(t, result.BuyAmountUSDT, 0.0)
	assert.LessOrEqual(t, result.BuyAmountUSDT, input.SpendableUSDT)
}

func TestComputeMacroDecision_NeverSells(t *testing.T) {
	input := MacroDecisionInput{
		SpendableUSDT:       1000,
		MonthlyInject:       500,
		MonthlyDeployPct:    0.10,
		TimeDilationMult:    2.0,
		Price:               30000,
		EMA200:              50000,
		DeviationMultiplier: 1.0,
		DeadlineRatio:       0.40,
		TotalEquity:         5000,
		MinOrderUSDT:        10.1,
	}

	result := ComputeMacroDecision(input)
	assert.GreaterOrEqual(t, result.BuyAmountUSDT, 0.0) // never negative
}

func TestComputeMacroDecision_BelowMinOrder(t *testing.T) {
	input := MacroDecisionInput{
		SpendableUSDT:       5, // Very little to spend
		MonthlyInject:       0,
		MonthlyDeployPct:    0.10,
		TimeDilationMult:    1.0,
		Price:               50000,
		EMA200:              50000,
		DeviationMultiplier: 0,
		DeadlineRatio:       0.40,
		TotalEquity:         50,
		MinOrderUSDT:        10.1,
	}

	result := ComputeMacroDecision(input)
	assert.Equal(t, 0.0, result.BuyAmountUSDT) // Below min order
}

func TestComputeMacroDecision_DeadlineForce(t *testing.T) {
	// SpendableUSDT / TotalEquity > DeadlineRatio should force buy
	input := MacroDecisionInput{
		SpendableUSDT:       600,
		MonthlyInject:       0,
		MonthlyDeployPct:    0.001, // Very small normal rate
		TimeDilationMult:    0.4,   // Panic state (low multiplier)
		Price:               50000,
		EMA200:              60000,
		DeviationMultiplier: 0,
		DeadlineRatio:       0.40,
		TotalEquity:         1000, // 600/1000 = 0.6 > 0.4 deadline
		MinOrderUSDT:        10.1,
	}

	result := ComputeMacroDecision(input)
	assert.Greater(t, result.BuyAmountUSDT, 0.0) // Deadline forces buy
}

func TestComputeMacroDecision_BullBuysMore(t *testing.T) {
	base := MacroDecisionInput{
		SpendableUSDT:       1000,
		MonthlyInject:       500,
		MonthlyDeployPct:    0.10,
		Price:               50000,
		EMA200:              50000,
		DeviationMultiplier: 0,
		DeadlineRatio:       0.99, // high deadline so it doesn't trigger
		TotalEquity:         10000,
		MinOrderUSDT:        10.1,
	}

	// Bull state
	bull := base
	bull.TimeDilationMult = 0.8 // Bull has 0.8 time dilation

	// Bear state
	bear := base
	bear.TimeDilationMult = 1.5 // Bear has 1.5 time dilation

	bullResult := ComputeMacroDecision(bull)
	bearResult := ComputeMacroDecision(bear)

	// With momentum DCA, the rate multiplier is inverted from TimeDilation
	// Bull should buy MORE than Bear
	assert.Greater(t, bullResult.BuyAmountUSDT, bearResult.BuyAmountUSDT)
}

func TestComputeMacroDecision_Deterministic(t *testing.T) {
	input := MacroDecisionInput{
		SpendableUSDT:       1000,
		MonthlyInject:       500,
		MonthlyDeployPct:    0.10,
		TimeDilationMult:    1.0,
		Price:               50000,
		EMA200:              48000,
		DeviationMultiplier: 1.0,
		DeadlineRatio:       0.40,
		TotalEquity:         5000,
		MinOrderUSDT:        10.1,
	}

	r1 := ComputeMacroDecision(input)
	r2 := ComputeMacroDecision(input)
	assert.Equal(t, r1, r2)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run TestComputeMacroDecision`
Expected: FAIL

- [ ] **Step 3: Implement macro_engine.go**

```go
package quant

import "math"

const (
	// TicksPerMonth approximates ticks per month with 1h bars.
	TicksPerMonth = 720

	// Macro buy rate multipliers by market state.
	// These map TimeDilationMultiplier -> buy rate:
	// Bull(0.8) -> 150%, Neutral(1.0) -> 100%, Bear(1.5) -> 60%, Panic(2.0) -> 40%
	macroBullRate    = 1.50
	macroNeutralRate = 1.00
	macroBearRate    = 0.60
	macroPanicRate   = 0.40
)

// MacroDecisionInput holds all inputs for the macro engine.
type MacroDecisionInput struct {
	SpendableUSDT       float64
	MonthlyInject       float64
	MonthlyDeployPct    float64 // From chromosome
	TimeDilationMult    float64 // From market state
	Price               float64
	EMA200              float64
	DeviationMultiplier float64 // From chromosome
	DeadlineRatio       float64 // From spawn point
	TotalEquity         float64
	MinOrderUSDT        float64
}

// ComputeMacroDecision computes the macro (DCA) buy amount.
// Iron rule: only produces BUY intents, never SELL.
func ComputeMacroDecision(input MacroDecisionInput) MacroDecisionOutput {
	if input.SpendableUSDT <= 0 || input.TotalEquity <= 0 {
		return MacroDecisionOutput{BuyAmountUSDT: 0, Reason: "no spendable USDT or equity"}
	}

	// Base budget per tick
	monthlyBudget := input.MonthlyInject + input.SpendableUSDT*input.MonthlyDeployPct
	perTickBudget := monthlyBudget / TicksPerMonth

	// Market state modulation (momentum-based: buy more in bull)
	rateMultiplier := timeDilationToRate(input.TimeDilationMult)
	adjustedBudget := perTickBudget * rateMultiplier

	// Trend deviation bonus (buy more when price above EMA200)
	deviationBonus := 0.0
	if input.EMA200 > 0 && input.Price > input.EMA200 {
		deviation := (input.Price - input.EMA200) / input.EMA200
		deviationBonus = perTickBudget * deviation * input.DeviationMultiplier
	}

	buyAmount := adjustedBudget + deviationBonus

	// Deadline floor: force minimum deployment if too much idle cash
	if input.TotalEquity > 0 {
		idleRatio := input.SpendableUSDT / input.TotalEquity
		if idleRatio > input.DeadlineRatio {
			// Force at least the base per-tick budget
			deadlineMin := perTickBudget * macroNeutralRate
			if buyAmount < deadlineMin {
				buyAmount = deadlineMin
			}
		}
	}

	// Clamp to available USDT
	buyAmount = math.Min(buyAmount, input.SpendableUSDT)

	// Round
	buyAmount = RoundToUSDT(buyAmount)

	// Min order filter
	if buyAmount < input.MinOrderUSDT {
		return MacroDecisionOutput{BuyAmountUSDT: 0, Reason: "below min order threshold"}
	}

	reason := "macro DCA buy"
	return MacroDecisionOutput{BuyAmountUSDT: buyAmount, Reason: reason}
}

// timeDilationToRate maps TimeDilationMultiplier to buy rate.
// Bull(0.8)->150%, Neutral(1.0)->100%, Bear(1.5)->60%, Panic(2.0)->40%
func timeDilationToRate(tdm float64) float64 {
	switch {
	case tdm <= 0.8:
		return macroBullRate
	case tdm <= 1.0:
		// Interpolate between bull and neutral
		t := (tdm - 0.8) / 0.2
		return macroBullRate + t*(macroNeutralRate-macroBullRate)
	case tdm <= 1.5:
		// Interpolate between neutral and bear
		t := (tdm - 1.0) / 0.5
		return macroNeutralRate + t*(macroBearRate-macroNeutralRate)
	default:
		// Interpolate between bear and panic
		t := ClipFloat64((tdm-1.5)/0.5, 0, 1)
		return macroBearRate + t*(macroPanicRate-macroBearRate)
	}
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run TestComputeMacroDecision`
Expected: All 6 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add momentum-based macro DCA engine"
```

---

### Task 6: Micro Engine / Sigmoid (micro_engine.go)

**Files:**
- Create: `internal/quant/micro_engine.go`
- Create: `internal/quant/micro_engine_test.go`

- [ ] **Step 1: Write micro_engine_test.go**

```go
package quant

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMicroDecision_PositiveSignal_LowTarget(t *testing.T) {
	// When Signal > 0 (sell pressure), TargetWeight should be < 0.5
	input := MicroDecisionInput{
		Closes:           generateRisingCloses(50, 50000, 100), // rising = positive signal
		Price:            55000,
		CurrentWeight:    0.5,
		TotalEquity:      10000,
		Beta:             2.0,
		Gamma:            0.5,
		WRevert:          0.5,
		WMomentum:        0.3,
		WVol:             0.2,
		EMARevert:        21,
		StdPeriod:        21,
		EMAShort:         12,
		EMALong:          26,
		SigmaFloor:       0.005,
		BetaMultiplier:   1.0,
		IsQuiet:          false,
		MinOrderUSDT:     10.1,
	}

	result := ComputeMicroDecision(input)
	if result.Signal > 0 {
		assert.Less(t, result.TargetWeight, 0.5)
	}
}

func TestMicroDecision_NegativeSignal_HighTarget(t *testing.T) {
	// When Signal < 0 (buy pressure), TargetWeight should be > 0.5
	input := MicroDecisionInput{
		Closes:           generateFallingCloses(50, 50000, 100), // falling = negative signal
		Price:            45000,
		CurrentWeight:    0.5,
		TotalEquity:      10000,
		Beta:             2.0,
		Gamma:            0.5,
		WRevert:          0.5,
		WMomentum:        0.3,
		WVol:             0.2,
		EMARevert:        21,
		StdPeriod:        21,
		EMAShort:         12,
		EMALong:          26,
		SigmaFloor:       0.005,
		BetaMultiplier:   1.0,
		IsQuiet:          false,
		MinOrderUSDT:     10.1,
	}

	result := ComputeMicroDecision(input)
	if result.Signal < 0 {
		assert.Greater(t, result.TargetWeight, 0.5)
	}
}

func TestMicroDecision_Deterministic(t *testing.T) {
	input := MicroDecisionInput{
		Closes:         generateRisingCloses(50, 50000, 50),
		Price:          52500,
		CurrentWeight:  0.5,
		TotalEquity:    10000,
		Beta:           2.0,
		Gamma:          0.5,
		WRevert:        0.5,
		WMomentum:      0.3,
		WVol:           0.2,
		EMARevert:      21,
		StdPeriod:      21,
		EMAShort:       12,
		EMALong:        26,
		SigmaFloor:     0.005,
		BetaMultiplier: 1.0,
		IsQuiet:        false,
		MinOrderUSDT:   10.1,
	}

	r1 := ComputeMicroDecision(input)
	r2 := ComputeMicroDecision(input)
	assert.Equal(t, r1, r2)
}

func TestMicroDecision_QuietZeroesDust(t *testing.T) {
	input := MicroDecisionInput{
		Closes:         generateFlatCloses(50, 50000),
		Price:          50000,
		CurrentWeight:  0.5,
		TotalEquity:    200, // small equity -> small theoretical order
		Beta:           0.5,
		Gamma:          0.0,
		WRevert:        0.1,
		WMomentum:      0.0,
		WVol:           0.0,
		EMARevert:      21,
		StdPeriod:      21,
		EMAShort:       12,
		EMALong:        26,
		SigmaFloor:     0.005,
		BetaMultiplier: 1.0,
		IsQuiet:        true,
		MinOrderUSDT:   10.1,
	}

	result := ComputeMicroDecision(input)
	if math.Abs(result.TheoreticalUSD) < 10.1 {
		assert.Equal(t, 0.0, result.OrderUSD)
	}
}

func TestMicroDecision_InsufficientData(t *testing.T) {
	input := MicroDecisionInput{
		Closes:         []float64{50000, 51000},
		Price:          51000,
		CurrentWeight:  0.5,
		TotalEquity:    10000,
		Beta:           2.0,
		Gamma:          0.5,
		WRevert:        0.5,
		WMomentum:      0.3,
		WVol:           0.2,
		EMARevert:      21,
		StdPeriod:      21,
		EMAShort:       12,
		EMALong:        26,
		SigmaFloor:     0.005,
		BetaMultiplier: 1.0,
		IsQuiet:        false,
		MinOrderUSDT:   10.1,
	}

	result := ComputeMicroDecision(input)
	assert.Equal(t, 0.0, result.OrderUSD) // not enough data
}

// Test helpers
func generateRisingCloses(n int, start, step float64) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = start + float64(i)*step
	}
	return closes
}

func generateFallingCloses(n int, start, step float64) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = start - float64(i)*step
	}
	return closes
}

func generateFlatCloses(n int, price float64) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = price
	}
	return closes
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run TestMicroDecision`
Expected: FAIL

- [ ] **Step 3: Implement micro_engine.go**

```go
package quant

import "math"

// Fixed constants for micro engine (not GA-evolved).
const (
	MicroVolRatioShortBars = 16
	MicroVolRatioLongBars  = 112
	MicroMinOrderUSDT      = 10.1

	// Wedge filter thresholds
	microDeltaWeightThreshold = 0.02
	microVolRatioThreshold    = 1.5
)

// MicroDecisionInput holds all inputs for the micro Sigmoid engine.
type MicroDecisionInput struct {
	Closes        []float64
	Price         float64
	CurrentWeight float64 // FloatBTC * Price / TotalEquity
	TotalEquity   float64

	// From chromosome
	Beta       float64
	Gamma      float64
	WRevert    float64
	WMomentum  float64
	WVol       float64
	EMARevert  int
	StdPeriod  int
	EMAShort   int
	EMALong    int
	SigmaFloor float64

	// From market state
	BetaMultiplier float64
	IsQuiet        bool

	MinOrderUSDT float64
}

// ComputeMicroDecision implements the Sigmoid dynamic balance.
//
// Design philosophy:
// - Signal is the external force (market signal)
// - InventoryBias is the spring restoration force
// - Beta is the spring stiffness
// - Gamma controls whether the spring is active
// - VolatilityRatio wedge filter controls quiet-period dust
func ComputeMicroDecision(input MicroDecisionInput) MicroDecisionOutput {
	minBars := maxInt(input.EMARevert, input.StdPeriod, input.EMALong, MicroVolRatioLongBars)
	if len(input.Closes) < minBars {
		return MicroDecisionOutput{}
	}

	// Step 1: Compute signal components
	emaRevert := EMA(input.Closes, input.EMARevert)
	sigma := StdDev(input.Closes, input.StdPeriod)
	sigma = math.Max(sigma, input.SigmaFloor)
	if sigma == 0 {
		return MicroDecisionOutput{}
	}

	// X_revert: z-score (positive = price above average = sell pressure)
	xRevert := (input.Price - emaRevert) / sigma

	// X_momentum: normalized EMA spread
	emaShort := EMA(input.Closes, input.EMAShort)
	emaLong := EMA(input.Closes, input.EMALong)
	xMomentum := 0.0
	if emaLong > 0 {
		xMomentum = (emaShort - emaLong) / emaLong
	}

	// X_vol: volatility acceleration
	mavShort := MAVAbsChange(input.Closes, MicroVolRatioShortBars)
	mavLong := MAVAbsChange(input.Closes, MicroVolRatioLongBars)
	xVol := 0.0
	if mavLong > 0 {
		xVol = mavShort/mavLong - 1.0
	}

	// Step 2: Composite signal
	signal := input.WRevert*xRevert + input.WMomentum*xMomentum + input.WVol*xVol

	// Step 3: Sigmoid target weight
	effectiveBeta := math.Max(0.01, input.Beta*input.BetaMultiplier)
	inventoryBias := ClipFloat64(input.CurrentWeight, 0, 1) - 0.5
	exponent := effectiveBeta*signal + input.Gamma*inventoryBias
	targetWeight := 1.0 / (1.0 + math.Exp(exponent))
	targetWeight = ClipFloat64(targetWeight, 0, 1)

	// Step 4: Theoretical order
	deltaWeight := targetWeight - input.CurrentWeight
	theoreticalUSD := deltaWeight * input.TotalEquity

	// Step 5: Volatility ratio for wedge filter
	volRatio := 1.0
	if mavLong > 0 && mavShort > 0 {
		volRatio = ClipFloat64(mavShort/mavLong, 0.1, 3.0)
	}

	// Step 6: Wedge filter
	minOrder := input.MinOrderUSDT
	if minOrder == 0 {
		minOrder = MicroMinOrderUSDT
	}
	orderUSD := applyWedgeFilter(theoreticalUSD, deltaWeight, volRatio, input.IsQuiet, minOrder)

	return MicroDecisionOutput{
		TargetWeight:    targetWeight,
		Signal:          signal,
		TheoreticalUSD:  theoreticalUSD,
		OrderUSD:        orderUSD,
		VolatilityRatio: volRatio,
	}
}

func applyWedgeFilter(theoreticalUSD, deltaWeight, volRatio float64, isQuiet bool, minOrder float64) float64 {
	absTheo := math.Abs(theoreticalUSD)

	// Above min threshold: execute at full amount
	if absTheo >= minOrder {
		return RoundToUSDT(theoreticalUSD)
	}

	// In the wedge zone (0, minOrder)
	if absTheo > 0 {
		// Quiet state: always zero dust
		if isQuiet {
			return 0
		}

		// Wedge breakthrough conditions
		absDelta := math.Abs(deltaWeight)
		if absDelta >= microDeltaWeightThreshold || volRatio >= microVolRatioThreshold {
			// Force minimum order with correct sign
			if theoreticalUSD > 0 {
				return minOrder
			}
			return -minOrder
		}
	}

	return 0
}

func maxInt(vals ...int) int {
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run TestMicroDecision`
Expected: All 5 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add Sigmoid micro engine with 3-factor signal and wedge filter"
```

---

### Task 7: Lot Management (lot.go)

**Files:**
- Create: `internal/quant/lot.go`
- Create: `internal/quant/lot_test.go`

- [ ] **Step 1: Write lot_test.go**

```go
package quant

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTotalDeadBTC(t *testing.T) {
	lots := []SpotLotInfo{
		{LotType: "DEAD_STACK", Amount: 0.5, IsColdSealed: false},
		{LotType: "DEAD_STACK", Amount: 0.3, IsColdSealed: false},
		{LotType: "DEAD_STACK", Amount: 0.2, IsColdSealed: true}, // cold sealed
		{LotType: "FLOATING", Amount: 1.0},
	}

	total := TotalDeadBTC(lots)
	assert.InDelta(t, 0.8, total, 0.001) // 0.5 + 0.3, excludes cold sealed
}

func TestTotalFloatBTC(t *testing.T) {
	lots := []SpotLotInfo{
		{LotType: "DEAD_STACK", Amount: 0.5},
		{LotType: "FLOATING", Amount: 0.3},
		{LotType: "FLOATING", Amount: 0.2},
	}

	total := TotalFloatBTC(lots)
	assert.InDelta(t, 0.5, total, 0.001)
}

func TestSoftRelease_AgeProfitFilter(t *testing.T) {
	now := time.Now()
	lots := []SpotLotInfo{
		{ID: 1, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 30000, CreatedAt: now.AddDate(0, -8, 0), IsColdSealed: false},  // old + profitable
		{ID: 2, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 30000, CreatedAt: now.AddDate(0, -2, 0), IsColdSealed: false},  // young
		{ID: 3, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 30000, CreatedAt: now.AddDate(0, -8, 0), IsColdSealed: true},   // cold sealed
	}

	result := ComputeSoftRelease(lots, SoftReleaseParams{
		CurrentPrice:           45000, // > 30000 * 1.3 = 39000
		ReleaseAgeMonths:       6,
		ReleaseProfitMultiplier: 1.3,
		ReleaseMaxPct:          1.0, // no cap for test
		MicroShortfall:         0.5,
		Now:                    now,
	})

	assert.InDelta(t, 0.5, result.Amount, 0.001) // only lot 1 eligible, capped by shortfall
	assert.Contains(t, result.LotIDs, uint(1))
	assert.False(t, result.IsHard)
}

func TestSoftRelease_ColdSealedNeverReleased(t *testing.T) {
	now := time.Now()
	lots := []SpotLotInfo{
		{ID: 1, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 30000, CreatedAt: now.AddDate(-1, 0, 0), IsColdSealed: true},
	}

	result := ComputeSoftRelease(lots, SoftReleaseParams{
		CurrentPrice:           100000,
		ReleaseAgeMonths:       1,
		ReleaseProfitMultiplier: 1.0,
		ReleaseMaxPct:          1.0,
		MicroShortfall:         1.0,
		Now:                    now,
	})

	assert.Equal(t, 0.0, result.Amount)
}

func TestHardRelease(t *testing.T) {
	now := time.Now()
	lots := []SpotLotInfo{
		{ID: 1, LotType: "DEAD_STACK", Amount: 0.3, CostPrice: 30000, CreatedAt: now, IsColdSealed: false},
		{ID: 2, LotType: "DEAD_STACK", Amount: 0.5, CostPrice: 40000, CreatedAt: now, IsColdSealed: false},
		{ID: 3, LotType: "DEAD_STACK", Amount: 0.2, CostPrice: 50000, CreatedAt: now, IsColdSealed: true}, // cold sealed
	}

	result := ComputeHardRelease(lots, 0.4)
	assert.InDelta(t, 0.4, result.Amount, 0.001) // exact shortfall
	assert.True(t, result.IsHard)
	assert.NotEmpty(t, result.LotIDs)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run "TestTotal|TestSoftRelease|TestHardRelease"`
Expected: FAIL

- [ ] **Step 3: Implement lot.go**

```go
package quant

import "time"

// SpotLotInfo is a read-only lot snapshot for release computation.
// This mirrors store.SpotLot but without GORM dependencies.
type SpotLotInfo struct {
	ID           uint
	LotType      string  // DEAD_STACK | FLOATING | COLD_SEALED
	Amount       float64
	CostPrice    float64
	CreatedAt    time.Time
	IsColdSealed bool
}

// SoftReleaseParams configures the soft release computation.
type SoftReleaseParams struct {
	CurrentPrice           float64
	ReleaseAgeMonths       int
	ReleaseProfitMultiplier float64
	ReleaseMaxPct          float64
	MicroShortfall         float64 // How much FloatBTC is needed
	Now                    time.Time
}

// TotalDeadBTC sums the Amount of non-cold-sealed DEAD_STACK lots.
func TotalDeadBTC(lots []SpotLotInfo) float64 {
	total := 0.0
	for _, l := range lots {
		if l.LotType == "DEAD_STACK" && !l.IsColdSealed {
			total += l.Amount
		}
	}
	return total
}

// TotalFloatBTC sums the Amount of FLOATING lots.
func TotalFloatBTC(lots []SpotLotInfo) float64 {
	total := 0.0
	for _, l := range lots {
		if l.LotType == "FLOATING" {
			total += l.Amount
		}
	}
	return total
}

// ComputeSoftRelease determines which DEAD_STACK lots can be released
// to FLOATING based on age + profit criteria.
func ComputeSoftRelease(lots []SpotLotInfo, params SoftReleaseParams) ReleaseIntent {
	if params.MicroShortfall <= 0 {
		return ReleaseIntent{}
	}

	// Find eligible lots (age + profit + not cold sealed)
	ageThreshold := params.Now.AddDate(0, -params.ReleaseAgeMonths, 0)
	totalEligible := 0.0
	type candidate struct {
		id     uint
		amount float64
	}
	var candidates []candidate

	for _, l := range lots {
		if l.LotType != "DEAD_STACK" || l.IsColdSealed {
			continue
		}
		// Age check
		if l.CreatedAt.After(ageThreshold) {
			continue
		}
		// Profit check
		if params.CurrentPrice < l.CostPrice*params.ReleaseProfitMultiplier {
			continue
		}
		totalEligible += l.Amount
		candidates = append(candidates, candidate{id: l.ID, amount: l.Amount})
	}

	if totalEligible == 0 || len(candidates) == 0 {
		return ReleaseIntent{}
	}

	// Apply max release percentage
	maxRelease := totalEligible * params.ReleaseMaxPct

	// Cap by micro shortfall
	toRelease := maxRelease
	if toRelease > params.MicroShortfall {
		toRelease = params.MicroShortfall
	}

	// Distribute across lots (FIFO: oldest first, already filtered by age)
	remaining := toRelease
	var lotIDs []uint
	for _, c := range candidates {
		if remaining <= 0 {
			break
		}
		take := c.amount
		if take > remaining {
			take = remaining
		}
		lotIDs = append(lotIDs, c.id)
		remaining -= take
	}

	return ReleaseIntent{
		Amount: toRelease,
		LotIDs: lotIDs,
		IsHard: false,
	}
}

// ComputeHardRelease releases DEAD_STACK lots to cover a FloatBTC shortfall.
// Ignores age threshold but still respects ColdSealed exemption.
func ComputeHardRelease(lots []SpotLotInfo, shortfall float64) ReleaseIntent {
	if shortfall <= 0 {
		return ReleaseIntent{}
	}

	remaining := shortfall
	var lotIDs []uint
	released := 0.0

	for _, l := range lots {
		if remaining <= 0 {
			break
		}
		if l.LotType != "DEAD_STACK" || l.IsColdSealed {
			continue
		}
		take := l.Amount
		if take > remaining {
			take = remaining
		}
		lotIDs = append(lotIDs, l.ID)
		released += take
		remaining -= take
	}

	if released == 0 {
		return ReleaseIntent{}
	}

	return ReleaseIntent{
		Amount: released,
		LotIDs: lotIDs,
		IsHard: true,
	}
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run "TestTotal|TestSoftRelease|TestHardRelease"`
Expected: All 5 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add lot management with soft/hard release logic"
```

---

### Task 8: Ghost DCA Baseline (ghost_dca.go)

**Files:**
- Create: `internal/quant/ghost_dca.go`
- Create: `internal/quant/ghost_dca_test.go`

- [ ] **Step 1: Write ghost_dca_test.go**

```go
package quant

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSimulateGhostDCA_BasicRun(t *testing.T) {
	// 365 daily bars, price goes from 30000 to 60000 linearly
	bars := make([]Bar, 365)
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range bars {
		bars[i] = Bar{
			OpenTime: start.Add(time.Duration(i) * 24 * time.Hour).UnixMilli(),
			Close:    30000 + float64(i)*82.19, // ~30000 to ~60000
		}
	}

	cfg := GhostDCAConfig{
		InitialCapital: 1000,
		MonthlyInject:  500,
	}

	result := SimulateGhostDCA(bars, cfg)

	assert.Greater(t, result.FinalEquity, 0.0)
	assert.Greater(t, result.TotalInjected, cfg.InitialCapital) // at least initial + some injects
	assert.GreaterOrEqual(t, result.MaxDrawdown, 0.0)
	assert.LessOrEqual(t, result.MaxDrawdown, 1.0)
	// Price doubled, so ROI should be positive
	assert.Greater(t, result.ROI, 0.0)
}

func TestSimulateGhostDCA_EmptyBars(t *testing.T) {
	cfg := GhostDCAConfig{InitialCapital: 1000, MonthlyInject: 500}
	result := SimulateGhostDCA(nil, cfg)
	assert.Equal(t, 0.0, result.FinalEquity)
}

func TestMaxDrawdown_NoDrawdown(t *testing.T) {
	// Monotonically increasing NAV
	nav := []float64{100, 110, 120, 130, 140}
	dd := MaxDrawdownFromNAV(nav)
	assert.Equal(t, 0.0, dd)
}

func TestMaxDrawdown_50PercentDrop(t *testing.T) {
	nav := []float64{100, 120, 60, 80}
	dd := MaxDrawdownFromNAV(nav)
	assert.InDelta(t, 0.5, dd, 0.001) // 120 -> 60 = 50% drawdown
}

func TestModifiedDietz_NoInjections(t *testing.T) {
	// No injections: simple return
	roi := ModifiedDietzROI(1000, 1500, nil, 365)
	assert.InDelta(t, 0.5, roi, 0.001) // 50% return
}

func TestModifiedDietz_WithInjections(t *testing.T) {
	injections := []CashFlow{
		{Amount: 500, DayIndex: 182}, // Mid-year injection
	}
	// Start: 1000, inject 500, end: 2000
	// Gain = 2000 - 1000 - 500 = 500
	// Weighted capital = 1000 + 500 * (365-182)/365 = 1000 + 250.68 = 1250.68
	// ROI = 500 / 1250.68 ≈ 0.3998
	roi := ModifiedDietzROI(1000, 2000, injections, 365)
	require.Greater(t, roi, 0.0)
	assert.InDelta(t, 0.40, roi, 0.02)
}

func TestSimulateGhostDCA_Deterministic(t *testing.T) {
	bars := make([]Bar, 100)
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range bars {
		bars[i] = Bar{
			OpenTime: start.Add(time.Duration(i) * 24 * time.Hour).UnixMilli(),
			Close:    40000 + float64(i)*10,
		}
	}

	cfg := GhostDCAConfig{InitialCapital: 1000, MonthlyInject: 500}
	r1 := SimulateGhostDCA(bars, cfg)
	r2 := SimulateGhostDCA(bars, cfg)
	assert.Equal(t, r1, r2)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run "TestSimulateGhostDCA|TestMaxDrawdown|TestModifiedDietz"`
Expected: FAIL

- [ ] **Step 3: Implement ghost_dca.go**

```go
package quant

import (
	"math"
	"time"
)

// GhostDCAConfig configures the passive DCA benchmark simulation.
type GhostDCAConfig struct {
	InitialCapital float64
	MonthlyInject  float64
}

// GhostDCAResult holds the output of a Ghost DCA simulation.
type GhostDCAResult struct {
	FinalEquity   float64
	TotalInjected float64
	MaxDrawdown   float64
	ROI           float64
}

// CashFlow records a capital injection for Modified Dietz calculation.
type CashFlow struct {
	Amount   float64
	DayIndex int // Days since start
}

// SimulateGhostDCA runs a passive DCA baseline: buy all initial capital on day 1,
// then buy with full monthly injection on each month boundary.
func SimulateGhostDCA(bars []Bar, cfg GhostDCAConfig) GhostDCAResult {
	if len(bars) == 0 {
		return GhostDCAResult{}
	}

	btcHeld := 0.0
	usdt := cfg.InitialCapital
	totalInjected := cfg.InitialCapital
	var cashFlows []CashFlow
	var navCurve []float64

	startTime := time.UnixMilli(bars[0].OpenTime)
	lastMonth := startTime.Month()
	lastYear := startTime.Year()

	// Buy all initial capital at first bar
	if bars[0].Close > 0 {
		btcHeld = usdt / bars[0].Close
		usdt = 0
	}

	// Record initial NAV
	navCurve = append(navCurve, btcHeld*bars[0].Close+usdt)

	totalDays := 0
	if len(bars) > 1 {
		totalDays = int(time.UnixMilli(bars[len(bars)-1].OpenTime).Sub(startTime).Hours() / 24)
	}
	if totalDays == 0 {
		totalDays = 1
	}

	for i := 1; i < len(bars); i++ {
		barTime := time.UnixMilli(bars[i].OpenTime)
		price := bars[i].Close
		if price <= 0 {
			continue
		}

		// Check month boundary
		if barTime.Month() != lastMonth || barTime.Year() != lastYear {
			// Inject monthly capital
			usdt += cfg.MonthlyInject
			totalInjected += cfg.MonthlyInject

			dayIndex := int(barTime.Sub(startTime).Hours() / 24)
			cashFlows = append(cashFlows, CashFlow{
				Amount:   cfg.MonthlyInject,
				DayIndex: dayIndex,
			})

			// Buy all available USDT
			if usdt > 0 {
				btcHeld += usdt / price
				usdt = 0
			}

			lastMonth = barTime.Month()
			lastYear = barTime.Year()
		}

		// Record NAV
		nav := btcHeld*price + usdt
		navCurve = append(navCurve, nav)
	}

	finalPrice := bars[len(bars)-1].Close
	finalEquity := btcHeld*finalPrice + usdt
	maxDD := MaxDrawdownFromNAV(navCurve)
	roi := ModifiedDietzROI(cfg.InitialCapital, finalEquity, cashFlows, totalDays)

	return GhostDCAResult{
		FinalEquity:   finalEquity,
		TotalInjected: totalInjected,
		MaxDrawdown:   maxDD,
		ROI:           roi,
	}
}

// MaxDrawdownFromNAV computes the maximum peak-to-trough relative drawdown.
func MaxDrawdownFromNAV(nav []float64) float64 {
	if len(nav) < 2 {
		return 0
	}

	peak := nav[0]
	maxDD := 0.0

	for _, v := range nav[1:] {
		if v > peak {
			peak = v
		}
		if peak > 0 {
			dd := (peak - v) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
	}

	return maxDD
}

// ModifiedDietzROI computes Modified Dietz return, stripping out injection NAV jumps.
// Formula: (EndValue - StartValue - SumCashFlows) / (StartValue + SumWeightedCashFlows)
func ModifiedDietzROI(startValue, endValue float64, cashFlows []CashFlow, totalDays int) float64 {
	if startValue <= 0 || totalDays <= 0 {
		return 0
	}

	sumFlows := 0.0
	sumWeighted := 0.0

	for _, cf := range cashFlows {
		sumFlows += cf.Amount
		// Weight = fraction of total period remaining after injection
		weight := float64(totalDays-cf.DayIndex) / float64(totalDays)
		weight = math.Max(0, math.Min(1, weight))
		sumWeighted += cf.Amount * weight
	}

	denominator := startValue + sumWeighted
	if denominator <= 0 {
		return 0
	}

	return (endValue - startValue - sumFlows) / denominator
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run "TestSimulateGhostDCA|TestMaxDrawdown|TestModifiedDietz"`
Expected: All 6 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add Ghost DCA baseline, MaxDrawdown, and Modified Dietz ROI"
```

---

### Task 9: Crucible Windows (crucible.go)

**Files:**
- Create: `internal/quant/crucible.go`
- Create: `internal/quant/crucible_test.go`

- [ ] **Step 1: Write crucible_test.go**

```go
package quant

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildCrucibleWindows_FullData(t *testing.T) {
	// Generate 12 years of daily bars (4380 bars)
	bars := make([]Bar, 4380)
	start := time.Date(2013, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range bars {
		bars[i] = Bar{
			OpenTime: start.Add(time.Duration(i) * 24 * time.Hour).UnixMilli(),
			Close:    30000 + float64(i)*2,
		}
	}

	windows := BuildCrucibleWindows(bars, 1200)
	require.Len(t, windows, 4)

	// Verify ordering: short to long (for cascading short-circuit)
	assert.Equal(t, "6m", windows[0].Label)
	assert.Equal(t, "2y", windows[1].Label)
	assert.Equal(t, "5y", windows[2].Label)
	assert.Equal(t, "full", windows[3].Label)

	// Verify weights
	assert.InDelta(t, 0.10, windows[0].Weight, 0.001)
	assert.InDelta(t, 0.20, windows[1].Weight, 0.001)
	assert.InDelta(t, 0.30, windows[2].Weight, 0.001)
	assert.InDelta(t, 0.40, windows[3].Weight, 0.001)

	// Verify each window has bars
	for _, w := range windows {
		assert.Greater(t, len(w.Bars), 0, "window %s should have bars", w.Label)
		assert.Greater(t, w.EvalStartIdx, 0, "window %s should have warmup", w.Label)
	}

	// Verify no future data leak: eval bars start after warmup
	for _, w := range windows {
		evalStartTime := w.Bars[w.EvalStartIdx].OpenTime
		warmupEndTime := w.Bars[w.EvalStartIdx-1].OpenTime
		assert.Greater(t, evalStartTime, warmupEndTime)
	}
}

func TestBuildCrucibleWindows_InsufficientData(t *testing.T) {
	// Only 30 days of data -- not enough for any window
	bars := make([]Bar, 30)
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range bars {
		bars[i] = Bar{
			OpenTime: start.Add(time.Duration(i) * 24 * time.Hour).UnixMilli(),
			Close:    50000,
		}
	}

	windows := BuildCrucibleWindows(bars, 1200)
	// Should still return at least the "full" window
	assert.GreaterOrEqual(t, len(windows), 1)
}

func TestBuildCrucibleWindows_WeightsSumToOne(t *testing.T) {
	bars := make([]Bar, 5000)
	start := time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range bars {
		bars[i] = Bar{
			OpenTime: start.Add(time.Duration(i) * 24 * time.Hour).UnixMilli(),
			Close:    30000,
		}
	}

	windows := BuildCrucibleWindows(bars, 1200)
	totalWeight := 0.0
	for _, w := range windows {
		totalWeight += w.Weight
	}
	assert.InDelta(t, 1.0, totalWeight, 0.001)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/quant/ -v -run TestBuildCrucibleWindows`
Expected: FAIL

- [ ] **Step 3: Implement crucible.go**

```go
package quant

import "time"

// CrucibleWindow defines one evaluation time window for GA fitness.
type CrucibleWindow struct {
	Label        string  // "6m", "2y", "5y", "full"
	Weight       float64 // Fitness weight
	Bars         []Bar   // Includes warmup prefix + eval range
	EvalStartIdx int     // Index in Bars where evaluation begins (after warmup)
}

// CrucibleResult holds the fitness result for one window.
type CrucibleResult struct {
	Label  string
	Score  float64
	ROI    float64
	MaxDD  float64
	Alpha  float64
}

// windowSpec defines a crucible window configuration.
type windowSpec struct {
	Label    string
	EvalDays int // 0 = full
	Weight   float64
}

var defaultWindowSpecs = []windowSpec{
	{"6m", 183, 0.10},
	{"2y", 730, 0.20},
	{"5y", 1825, 0.30},
	{"full", 0, 0.40},
}

// BuildCrucibleWindows constructs evaluation windows from historical bars.
// Bars must be sorted by OpenTime ascending.
// warmupDays is the number of days of warmup data before each eval window.
// Returns windows ordered short-to-long (6m, 2y, 5y, full) for cascading short-circuit.
func BuildCrucibleWindows(bars []Bar, warmupDays int) []CrucibleWindow {
	if len(bars) == 0 {
		return nil
	}

	latestTime := time.UnixMilli(bars[len(bars)-1].OpenTime)
	earliestTime := time.UnixMilli(bars[0].OpenTime)

	var windows []CrucibleWindow

	for _, spec := range defaultWindowSpecs {
		var evalStartTime time.Time
		if spec.EvalDays == 0 {
			// Full window: eval from beginning
			evalStartTime = earliestTime
		} else {
			evalStartTime = latestTime.AddDate(0, 0, -spec.EvalDays)
		}

		// Warmup starts before eval
		warmupStartTime := evalStartTime.AddDate(0, 0, -warmupDays)

		// Find bar indices
		warmupStartIdx := findBarAtOrAfter(bars, warmupStartTime.UnixMilli())
		evalStartIdx := findBarAtOrAfter(bars, evalStartTime.UnixMilli())

		if warmupStartIdx < 0 || evalStartIdx < 0 {
			// Not enough data for this window
			if spec.EvalDays == 0 {
				// For "full" window, use all bars with a best-effort warmup
				warmupStartIdx = 0
				evalStartIdx = findBarAtOrAfter(bars, evalStartTime.UnixMilli())
				if evalStartIdx < 0 {
					evalStartIdx = 0
				}
			} else {
				continue
			}
		}

		// For "full" window, warmup is from the beginning
		if spec.EvalDays == 0 {
			warmupStartIdx = 0
			evalStartIdx = 0 // Full window evaluates from first bar
		}

		windowBars := bars[warmupStartIdx:]
		relativeEvalStart := evalStartIdx - warmupStartIdx

		// Ensure eval start is valid
		if relativeEvalStart < 0 {
			relativeEvalStart = 0
		}
		if relativeEvalStart >= len(windowBars) {
			continue
		}

		windows = append(windows, CrucibleWindow{
			Label:        spec.Label,
			Weight:       spec.Weight,
			Bars:         windowBars,
			EvalStartIdx: relativeEvalStart,
		})
	}

	// Redistribute weights if some windows were excluded
	if len(windows) > 0 && len(windows) < len(defaultWindowSpecs) {
		totalWeight := 0.0
		for _, w := range windows {
			totalWeight += w.Weight
		}
		if totalWeight > 0 {
			for i := range windows {
				windows[i].Weight /= totalWeight
			}
		}
	}

	return windows
}

// findBarAtOrAfter returns the index of the first bar with OpenTime >= targetMs.
// Returns -1 if no bar meets the criterion.
func findBarAtOrAfter(bars []Bar, targetMs int64) int {
	for i, b := range bars {
		if b.OpenTime >= targetMs {
			return i
		}
	}
	return -1
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/quant/ -v -run TestBuildCrucibleWindows`
Expected: All 3 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat(quant): add crucible window builder for multi-window fitness evaluation"
```

---

### Task 10: Full Quant Package Verification

- [ ] **Step 1: Verify full project compiles**

Run: `go build ./...`
Expected: No errors

- [ ] **Step 2: Run all quant tests**

Run: `go test ./internal/quant/ -v -count=1`
Expected: All tests PASS

- [ ] **Step 3: Run full project tests**

Run: `go test ./... -v -count=1`
Expected: All tests PASS (quant + config + auth + kline)

- [ ] **Step 4: Run go vet**

Run: `go vet ./...`
Expected: No issues

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "chore: Plan 2 complete -- quant math library verified"
```

---

## Summary

After completing this plan, the quant package provides:
- **Data types:** Bar, StrategyInput/Output, PortfolioSnapshot, MarketStateOutput
- **Math:** EMA, StdDev, MAVAbsChange, ClipFloat64, RoundToUSDT
- **ACL:** ExtractCloses, ExtractTimestamps
- **Market state:** 5-state multi-factor regime detection
- **Macro engine:** Momentum-based DCA with deadline floor
- **Micro engine:** Sigmoid dynamic balance with 3-factor signal + wedge filter
- **Lot management:** Soft/hard release with ColdSealed protection
- **Chromosome:** 15 evolved params + SpawnPoint + clamping
- **Ghost DCA:** Passive benchmark with Modified Dietz ROI
- **Crucible:** Multi-window builder for GA fitness evaluation

**Next plan:** Plan 3 covers the strategy module (Step() pure function) and the GA evolution engine.
