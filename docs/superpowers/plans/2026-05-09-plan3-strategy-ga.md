# Plan 3: Strategy Module + GA Evolution Engine (Phases 4-5)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the strategy `Step()` pure function (Phase 4) and the complete GA evolution engine with backtest adapter (Phase 5), producing a system where parameter optimization can run end-to-end.

**Architecture:** The strategy module (`internal/strategies/sigmoid_btc/`) is a thin orchestrator calling `quant.*` functions. The GA engine (`internal/saas/ga/`) drives evolution through the `EvolvableStrategy` interface. A backtest adapter bridges the two.

**Tech Stack:** Go stdlib, `internal/quant` package (already built), testify

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md` sections 5-7

**Existing code:** `internal/quant/` has all math, market state, macro/micro engines, genome, Ghost DCA, crucible. `internal/saas/store/` has GORM models.

---

## File Structure

```
internal/
├── strategies/
│   └── sigmoid_btc/
│       ├── manifest.go          # Strategy ID, name, version metadata
│       ├── params.go            # Parse Chromosome + SpawnPoint from JSON
│       ├── state.go             # RuntimeState struct for cross-tick persistence
│       ├── step.go              # Step() pure function -- the core
│       └── step_test.go         # Step() tests
├── adapters/
│   └── backtest/
│       ├── adapter.go           # RunBacktest: iterates bars calling Step()
│       └── adapter_test.go      # Backtest determinism + basic result tests
└── saas/
    └── ga/
        ├── evolvable.go         # EvolvableStrategy interface + EvaluablePlan
        ├── sigmoid_evolvable.go # SigmoidBTC implementation of EvolvableStrategy
        ├── engine.go            # GA main engine (RunEpoch, selection, crossover, mutation)
        └── engine_test.go       # GA behavior tests
```

---

### Task 1: Strategy Manifest + Params + State

**Files:**
- Create: `internal/strategies/sigmoid_btc/manifest.go`
- Create: `internal/strategies/sigmoid_btc/params.go`
- Create: `internal/strategies/sigmoid_btc/state.go`

These are small type-definition files with no complex logic.

- [ ] **Step 1: Create manifest.go**

```go
package sigmoid_btc

const (
	StrategyID  = "sigmoid-btc-v1"
	Name        = "Sigmoid BTC Spot"
	Version     = "1.0.0"
	IsSpot      = true
	Description = "Dynamic BTC spot accumulation with Sigmoid rebalancing and GA-evolved parameters"
)
```

- [ ] **Step 2: Create params.go**

```go
package sigmoid_btc

import (
	"encoding/json"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

// Params holds the decoded parameters for a single Step() call.
type Params struct {
	Chromosome quant.Chromosome
	Spawn      quant.SpawnPoint
}

// ParamPack is the JSON structure stored in GeneRecord.ParamPack.
type ParamPack struct {
	SigmoidBTCConfig json.RawMessage `json:"sigmoid_btc_config"`
	SpawnPoint       json.RawMessage `json:"spawn_point"`
}

// DecodeParams parses a ParamPack JSON blob into Params.
// Returns default values if raw is nil or decode fails.
func DecodeParams(raw []byte) Params {
	if len(raw) == 0 {
		return Params{
			Chromosome: quant.DefaultSeedChromosome,
			Spawn:      quant.DefaultSpawnPoint,
		}
	}

	var pack ParamPack
	if err := json.Unmarshal(raw, &pack); err != nil {
		return Params{
			Chromosome: quant.DefaultSeedChromosome,
			Spawn:      quant.DefaultSpawnPoint,
		}
	}

	var chromo quant.Chromosome
	if err := json.Unmarshal(pack.SigmoidBTCConfig, &chromo); err != nil {
		chromo = quant.DefaultSeedChromosome
	}

	var spawn quant.SpawnPoint
	if err := json.Unmarshal(pack.SpawnPoint, &spawn); err != nil {
		spawn = quant.DefaultSpawnPoint
	}

	return Params{Chromosome: chromo, Spawn: spawn}
}

// EncodeParams serializes Params into a ParamPack JSON blob.
func EncodeParams(p Params) ([]byte, error) {
	chromoJSON, err := json.Marshal(p.Chromosome)
	if err != nil {
		return nil, err
	}
	spawnJSON, err := json.Marshal(p.Spawn)
	if err != nil {
		return nil, err
	}
	pack := ParamPack{
		SigmoidBTCConfig: chromoJSON,
		SpawnPoint:       spawnJSON,
	}
	return json.Marshal(pack)
}
```

- [ ] **Step 3: Create state.go**

```go
package sigmoid_btc

// RuntimeState holds strategy state that persists across ticks.
type RuntimeState struct {
	LastProcessedBarTime int64   `json:"last_processed_bar_time"`
	TickCount            int     `json:"tick_count"`
	LastMarketState      string  `json:"last_market_state"`
	LastMacroOrderUSDT   float64 `json:"last_macro_order_usdt"`
	LastMicroOrderUSD    float64 `json:"last_micro_order_usd"`
	LastTargetWeight     float64 `json:"last_target_weight"`
}
```

- [ ] **Step 4: Verify compilation**

Run: `go build ./internal/strategies/...`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(strategy): add sigmoid-btc manifest, params, and runtime state"
```

---

### Task 2: Step() Pure Function

**Files:**
- Create: `internal/strategies/sigmoid_btc/step.go`
- Create: `internal/strategies/sigmoid_btc/step_test.go`

- [ ] **Step 1: Write step_test.go**

Tests must verify Step() is a pure function with correct orchestration:

```go
package sigmoid_btc

import (
	"testing"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeTestCloses(n int, start, step float64) []float64 {
	c := make([]float64, n)
	for i := range c {
		c[i] = start + float64(i)*step
	}
	return c
}

func makeTestTimestamps(n int, startMs, intervalMs int64) []int64 {
	ts := make([]int64, n)
	for i := range ts {
		ts[i] = startMs + int64(i)*intervalMs
	}
	return ts
}

func defaultTestInput() (quant.StrategyInput, Params) {
	n := 250
	closes := makeTestCloses(n, 30000, 50)
	timestamps := makeTestTimestamps(n, 1609459200000, 3600000) // hourly from 2021-01-01

	input := quant.StrategyInput{
		Closes:     closes,
		Timestamps: timestamps,
		Price:      closes[n-1],
		Portfolio: quant.PortfolioSnapshot{
			USDTBalance: 5000,
			DeadBTC:     0.1,
			FloatBTC:    0.05,
		},
		CurrentBarTime: timestamps[n-1],
		TickIndex:      100,
	}

	params := Params{
		Chromosome: quant.DefaultSeedChromosome,
		Spawn:      quant.DefaultSpawnPoint,
	}

	return input, params
}

func TestStep_ProducesOutput(t *testing.T) {
	input, params := defaultTestInput()
	output := Step(input, params)

	// Should always produce a market state
	assert.NotEmpty(t, output.MarketState.State)

	// Should produce at least one order intent or no-op
	// (depends on market conditions, but output struct should be populated)
	assert.NotNil(t, output.RuntimeState)
}

func TestStep_Deterministic(t *testing.T) {
	input, params := defaultTestInput()
	r1 := Step(input, params)
	r2 := Step(input, params)

	assert.Equal(t, r1.MarketState, r2.MarketState)
	if r1.MacroOrder != nil && r2.MacroOrder != nil {
		assert.Equal(t, r1.MacroOrder.BuyAmountUSDT, r2.MacroOrder.BuyAmountUSDT)
	}
	if r1.MicroOrder != nil && r2.MicroOrder != nil {
		assert.Equal(t, r1.MicroOrder.OrderUSD, r2.MicroOrder.OrderUSD)
		assert.Equal(t, r1.MicroOrder.TargetWeight, r2.MicroOrder.TargetWeight)
	}
}

func TestStep_InsufficientData(t *testing.T) {
	input := quant.StrategyInput{
		Closes:     []float64{50000, 51000},
		Timestamps: []int64{1000, 2000},
		Price:      51000,
		Portfolio: quant.PortfolioSnapshot{USDTBalance: 1000},
	}
	params := Params{
		Chromosome: quant.DefaultSeedChromosome,
		Spawn:      quant.DefaultSpawnPoint,
	}

	output := Step(input, params)
	assert.Nil(t, output.MacroOrder)
	assert.Nil(t, output.MicroOrder)
}

func TestStep_MacroOnlyBuys(t *testing.T) {
	input, params := defaultTestInput()
	output := Step(input, params)

	if output.MacroOrder != nil {
		assert.GreaterOrEqual(t, output.MacroOrder.BuyAmountUSDT, 0.0)
	}
}

func TestStep_NoPanicOnZeroEquity(t *testing.T) {
	input := quant.StrategyInput{
		Closes:     makeTestCloses(250, 30000, 50),
		Timestamps: makeTestTimestamps(250, 1609459200000, 3600000),
		Price:      42500,
		Portfolio:  quant.PortfolioSnapshot{}, // all zeros
	}
	params := Params{
		Chromosome: quant.DefaultSeedChromosome,
		Spawn:      quant.DefaultSpawnPoint,
	}

	require.NotPanics(t, func() {
		Step(input, params)
	})
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/strategies/sigmoid_btc/ -v`
Expected: FAIL -- `Step` not defined

- [ ] **Step 3: Implement step.go**

```go
package sigmoid_btc

import (
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

// MinBarsRequired is the minimum number of bars needed for Step() to produce decisions.
const MinBarsRequired = 201

// Step is the strategy's pure decision function.
// It takes a complete input snapshot and returns decision intents.
//
// Iron rules enforced by this function:
// - No network requests, database reads, file I/O, or time.Now()
// - No if-isBacktest branches
// - Only consumes []float64 closes, not quant.Bar
func Step(input quant.StrategyInput, params Params) quant.StrategyOutput {
	output := quant.StrategyOutput{
		RuntimeState: make(map[string]interface{}),
	}

	// 1. Data sufficiency check
	if len(input.Closes) < MinBarsRequired {
		return output
	}

	price := input.Price
	if price <= 0 {
		return output
	}

	portfolio := input.Portfolio
	chromo := params.Chromosome

	// 2. Compute derived portfolio values
	totalEquity := portfolio.TotalEquity(price)
	if totalEquity <= 0 {
		return output
	}

	spendableUSDT := portfolio.USDTBalance - totalEquity*chromo.MicroReservePct
	if spendableUSDT < 0 {
		spendableUSDT = 0
	}

	currentMicroWeight := 0.0
	if totalEquity > 0 {
		currentMicroWeight = portfolio.FloatBTC * price / totalEquity
	}

	// 3. Market state detection
	marketState := quant.ComputeMarketState(input.Closes)
	output.MarketState = marketState

	// 4. Macro engine (DCA buy only)
	ema200 := quant.EMA(input.Closes, 200)
	macroInput := quant.MacroDecisionInput{
		SpendableUSDT:       spendableUSDT,
		MonthlyInject:       0, // In live mode, inject comes from SpawnPoint; in backtest, from plan
		MonthlyDeployPct:    chromo.MonthlyDeployPct,
		TimeDilationMult:    marketState.TimeDilationMultiplier,
		Price:               price,
		EMA200:              ema200,
		DeviationMultiplier: chromo.DeviationMultiplier,
		DeadlineRatio:       0.40, // Default; could come from SpawnPoint
		TotalEquity:         totalEquity,
		MinOrderUSDT:        quant.MicroMinOrderUSDT,
	}
	macroResult := quant.ComputeMacroDecision(macroInput)
	if macroResult.BuyAmountUSDT > 0 {
		output.MacroOrder = &macroResult
	}

	// 5. Micro engine (Sigmoid dynamic balance)
	microInput := quant.MicroDecisionInput{
		Closes:         input.Closes,
		Price:          price,
		CurrentWeight:  currentMicroWeight,
		TotalEquity:    totalEquity,
		Beta:           chromo.Beta,
		Gamma:          chromo.Gamma,
		WRevert:        chromo.WRevert,
		WMomentum:      chromo.WMomentum,
		WVol:           chromo.WVol,
		EMARevert:      chromo.EMARevert,
		StdPeriod:      chromo.StdPeriod,
		EMAShort:       chromo.EMAShort,
		EMALong:        chromo.EMALong,
		SigmaFloor:     chromo.SigmaFloor,
		BetaMultiplier: marketState.BetaMultiplier,
		IsQuiet:        marketState.IsQuiet,
		MinOrderUSDT:   quant.MicroMinOrderUSDT,
	}
	microResult := quant.ComputeMicroDecision(microInput)
	if microResult.OrderUSD != 0 {
		output.MicroOrder = &microResult
	}

	// 6. Update runtime state
	output.RuntimeState["last_processed_bar_time"] = input.CurrentBarTime
	output.RuntimeState["tick_count"] = input.TickIndex + 1
	output.RuntimeState["last_market_state"] = marketState.State
	if macroResult.BuyAmountUSDT > 0 {
		output.RuntimeState["last_macro_order_usdt"] = macroResult.BuyAmountUSDT
	}
	if microResult.OrderUSD != 0 {
		output.RuntimeState["last_micro_order_usd"] = microResult.OrderUSD
		output.RuntimeState["last_target_weight"] = microResult.TargetWeight
	}

	return output
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/strategies/sigmoid_btc/ -v -count=1`
Expected: All 5 tests PASS

- [ ] **Step 5: Verify no I/O imports**

Run: `grep -r "net/http\|database/sql\|os\.\|time\.Now" internal/strategies/`
Expected: No matches (strategy package is pure)

- [ ] **Step 6: Commit**

```bash
git add . && git commit -m "feat(strategy): implement Step() pure function for sigmoid-btc"
```

---

### Task 3: Backtest Adapter

**Files:**
- Create: `internal/adapters/backtest/adapter.go`
- Create: `internal/adapters/backtest/adapter_test.go`

- [ ] **Step 1: Write adapter_test.go**

```go
package backtest

import (
	"testing"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeSyntheticBars(n int, startPrice float64) []quant.Bar {
	bars := make([]quant.Bar, n)
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	price := startPrice
	for i := range bars {
		// Gentle uptrend with small oscillation
		price = startPrice + float64(i)*10 + float64(i%7)*5
		bars[i] = quant.Bar{
			OpenTime: start.Add(time.Duration(i) * time.Hour).UnixMilli(),
			Open:     price - 50,
			High:     price + 100,
			Low:      price - 100,
			Close:    price,
			Volume:   float64(100 + i%50),
		}
	}
	return bars
}

func TestRunBacktest_ProducesResult(t *testing.T) {
	bars := makeSyntheticBars(2000, 30000)
	cfg := BacktestConfig{
		Chromosome:     quant.DefaultSeedChromosome,
		Spawn:          quant.DefaultSpawnPoint,
		InitialUSDT:    10000,
		MonthlyInject:  500,
		FeeRate:        0.001,
		EvalStartIndex: 0,
	}

	result, err := RunBacktest(bars, cfg)
	require.NoError(t, err)

	assert.Greater(t, result.FinalEquity, 0.0)
	assert.GreaterOrEqual(t, result.MaxDrawdown, 0.0)
	assert.LessOrEqual(t, result.MaxDrawdown, 1.0)
	assert.Greater(t, result.TotalTicks, 0)
}

func TestRunBacktest_Deterministic(t *testing.T) {
	bars := makeSyntheticBars(1000, 40000)
	cfg := BacktestConfig{
		Chromosome:     quant.DefaultSeedChromosome,
		Spawn:          quant.DefaultSpawnPoint,
		InitialUSDT:    5000,
		MonthlyInject:  0,
		FeeRate:        0.001,
		EvalStartIndex: 0,
	}

	r1, err1 := RunBacktest(bars, cfg)
	r2, err2 := RunBacktest(bars, cfg)
	require.NoError(t, err1)
	require.NoError(t, err2)

	assert.Equal(t, r1.FinalEquity, r2.FinalEquity)
	assert.Equal(t, r1.MaxDrawdown, r2.MaxDrawdown)
	assert.Equal(t, r1.TotalTicks, r2.TotalTicks)
	assert.Equal(t, r1.ROI, r2.ROI)
}

func TestRunBacktest_InsufficientBars(t *testing.T) {
	bars := makeSyntheticBars(10, 30000)
	cfg := BacktestConfig{
		Chromosome:  quant.DefaultSeedChromosome,
		Spawn:       quant.DefaultSpawnPoint,
		InitialUSDT: 10000,
	}

	result, err := RunBacktest(bars, cfg)
	require.NoError(t, err)
	assert.Equal(t, 0, result.TotalTicks) // No ticks processed
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/adapters/backtest/ -v`
Expected: FAIL

- [ ] **Step 3: Implement adapter.go**

```go
package backtest

import (
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	sigmoid "github.com/KeLeQuantSaas/KeLeQuantSaas/internal/strategies/sigmoid_btc"
)

// BacktestConfig holds all configuration for a single backtest run.
type BacktestConfig struct {
	Chromosome     quant.Chromosome
	Spawn          quant.SpawnPoint
	InitialUSDT    float64
	MonthlyInject  float64
	FeeRate        float64
	EvalStartIndex int // Index in bars where scoring begins (after warmup)
}

// BacktestResult holds the output of a backtest run.
type BacktestResult struct {
	FinalEquity float64
	TotalTicks  int
	MaxDrawdown float64
	ROI         float64
	NAVCurve    []float64
}

// RunBacktest iterates over bars calling Step() to simulate strategy performance.
// This uses the SAME Step() function as live trading (strategy isomorphism).
func RunBacktest(bars []quant.Bar, cfg BacktestConfig) (BacktestResult, error) {
	if len(bars) < sigmoid.MinBarsRequired {
		return BacktestResult{}, nil
	}

	// Initialize portfolio
	portfolio := quant.PortfolioSnapshot{
		USDTBalance: cfg.InitialUSDT,
	}

	// Track state
	closes := quant.ExtractCloses(bars)
	timestamps := quant.ExtractTimestamps(bars)
	var navCurve []float64
	var cashFlows []quant.CashFlow
	totalInjected := cfg.InitialUSDT
	tickCount := 0

	startTime := time.UnixMilli(bars[0].OpenTime)
	lastMonth := startTime.Month()
	lastYear := startTime.Year()

	params := sigmoid.Params{
		Chromosome: cfg.Chromosome,
		Spawn:      cfg.Spawn,
	}

	for i := sigmoid.MinBarsRequired; i < len(bars); i++ {
		price := bars[i].Close
		if price <= 0 {
			continue
		}

		barTime := time.UnixMilli(bars[i].OpenTime)

		// Monthly injection
		if cfg.MonthlyInject > 0 && (barTime.Month() != lastMonth || barTime.Year() != lastYear) {
			portfolio.USDTBalance += cfg.MonthlyInject
			totalInjected += cfg.MonthlyInject

			dayIndex := int(barTime.Sub(startTime).Hours() / 24)
			cashFlows = append(cashFlows, quant.CashFlow{
				Amount:   cfg.MonthlyInject,
				DayIndex: dayIndex,
			})

			lastMonth = barTime.Month()
			lastYear = barTime.Year()
		}

		// Build input (ACL: only closes and timestamps, no Bar)
		windowEnd := i + 1
		input := quant.StrategyInput{
			Closes:         closes[:windowEnd],
			Timestamps:     timestamps[:windowEnd],
			Price:          price,
			Portfolio:      portfolio,
			CurrentBarTime: bars[i].OpenTime,
			TickIndex:      tickCount,
		}

		// Call Step() -- same function as live trading
		output := sigmoid.Step(input, params)
		tickCount++

		// Execute macro order (simulate)
		if output.MacroOrder != nil && output.MacroOrder.BuyAmountUSDT > 0 {
			buyUSDT := output.MacroOrder.BuyAmountUSDT
			if buyUSDT > portfolio.USDTBalance {
				buyUSDT = portfolio.USDTBalance
			}
			fee := buyUSDT * cfg.FeeRate
			netUSDT := buyUSDT - fee
			btcBought := netUSDT / price
			portfolio.USDTBalance -= buyUSDT
			portfolio.DeadBTC += btcBought
		}

		// Execute micro order (simulate)
		if output.MicroOrder != nil && output.MicroOrder.OrderUSD != 0 {
			orderUSD := output.MicroOrder.OrderUSD
			if orderUSD > 0 {
				// BUY floating
				buyUSDT := orderUSD
				if buyUSDT > portfolio.USDTBalance {
					buyUSDT = portfolio.USDTBalance
				}
				fee := buyUSDT * cfg.FeeRate
				netUSDT := buyUSDT - fee
				btcBought := netUSDT / price
				portfolio.USDTBalance -= buyUSDT
				portfolio.FloatBTC += btcBought
			} else {
				// SELL floating
				sellUSD := -orderUSD
				btcToSell := sellUSD / price
				if btcToSell > portfolio.FloatBTC {
					btcToSell = portfolio.FloatBTC
				}
				grossUSDT := btcToSell * price
				fee := grossUSDT * cfg.FeeRate
				portfolio.FloatBTC -= btcToSell
				portfolio.USDTBalance += grossUSDT - fee
			}
		}

		// Record NAV
		nav := portfolio.TotalEquity(price)
		navCurve = append(navCurve, nav)
	}

	if len(navCurve) == 0 {
		return BacktestResult{}, nil
	}

	finalPrice := bars[len(bars)-1].Close
	finalEquity := portfolio.TotalEquity(finalPrice)
	maxDD := quant.MaxDrawdownFromNAV(navCurve)

	totalDays := int(time.UnixMilli(bars[len(bars)-1].OpenTime).Sub(startTime).Hours() / 24)
	if totalDays == 0 {
		totalDays = 1
	}
	roi := quant.ModifiedDietzROI(cfg.InitialUSDT, finalEquity, cashFlows, totalDays)

	return BacktestResult{
		FinalEquity: finalEquity,
		TotalTicks:  tickCount,
		MaxDrawdown: maxDD,
		ROI:         roi,
		NAVCurve:    navCurve,
	}, nil
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/adapters/backtest/ -v -count=1`
Expected: All 3 tests PASS

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(backtest): add backtest adapter calling Step() over bar history"
```

---

### Task 4: EvolvableStrategy Interface + SigmoidBTC Implementation

**Files:**
- Create: `internal/saas/ga/evolvable.go`
- Create: `internal/saas/ga/sigmoid_evolvable.go`

- [ ] **Step 1: Create evolvable.go (interface + types)**

```go
package ga

import "context"

// Gene is an opaque carrier. The engine never reads internal fields.
type Gene = interface{}

// DCABaseline holds precomputed Ghost DCA results for one crucible window.
type DCABaseline struct {
	FinalEquity float64
	TotalInjected float64
	MaxDrawdown float64
	ROI         float64
}

// EvaluablePlan is built at epoch start and is immutable for the entire generation.
type EvaluablePlan struct {
	Pair         string
	TemplateName string
	Spawn        interface{} // *quant.SpawnPoint
	LotStep      float64
	LotMin       float64
	Windows      []WindowPlan
	DCABaselines []DCABaseline
}

// WindowPlan holds one crucible window with its precomputed DCA baseline index.
type WindowPlan struct {
	Label        string
	Weight       float64
	Bars         interface{} // []quant.Bar
	EvalStartIdx int
}

// EpochResult holds the output of a completed evolution epoch.
type EpochResult struct {
	BestScore    float64
	BestGene     Gene
	ParamPackJSON []byte
	Generations  int
}

// EvolvableStrategy is the 8-verb contract between the GA engine and a strategy.
// The engine operates on opaque Gene values through this interface.
type EvolvableStrategy interface {
	// StrategyID returns the unique strategy identifier.
	StrategyID() string

	// Sample generates a random gene from the legal space.
	Sample(rng RNG) Gene

	// Mutate applies additive Gaussian mutation to a gene.
	Mutate(gene Gene, prob, scale float64, rng RNG) Gene

	// Crossover produces a child from two parents (uniform crossover).
	Crossover(p1, p2 Gene, rng RNG) Gene

	// Fingerprint returns a unique hash for dedup (FNV-1a, 1e-6 precision).
	Fingerprint(gene Gene) uint64

	// Evaluate runs multi-window fitness evaluation.
	Evaluate(ctx context.Context, gene Gene, plan *EvaluablePlan) (float64, error)

	// DecodeElite deserializes a gene from DB JSON. Returns default on failure.
	DecodeElite(raw []byte) Gene

	// EncodeResult serializes a gene + spawn into ParamPack JSON.
	EncodeResult(gene Gene, spawn interface{}) ([]byte, error)
}

// RNG abstracts random number generation for testability.
type RNG interface {
	Float64() float64
	NormFloat64() float64
	Intn(n int) int
}
```

- [ ] **Step 2: Create sigmoid_evolvable.go**

```go
package ga

import (
	"context"
	"encoding/binary"
	"hash/fnv"
	"math"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/adapters/backtest"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

const (
	fatalFitnessScore = -99999.0
	fatalMaxDD        = 0.88
	ddPenaltyCoeff    = 1.5
)

// SigmoidBTCEvolvable implements EvolvableStrategy for the sigmoid-btc strategy.
type SigmoidBTCEvolvable struct{}

func NewSigmoidBTCEvolvable() *SigmoidBTCEvolvable {
	return &SigmoidBTCEvolvable{}
}

func (s *SigmoidBTCEvolvable) StrategyID() string {
	return "sigmoid-btc-v1"
}

func (s *SigmoidBTCEvolvable) Sample(rng RNG) Gene {
	c := quant.Chromosome{
		WRevert:                randomInRange(rng, quant.HardBounds["WRevert"]),
		WMomentum:              randomInRange(rng, quant.HardBounds["WMomentum"]),
		WVol:                   randomInRange(rng, quant.HardBounds["WVol"]),
		EMARevert:              randomIntInRange(rng, quant.IntBounds["EMARevert"]),
		StdPeriod:              randomIntInRange(rng, quant.IntBounds["StdPeriod"]),
		EMAShort:               randomIntInRange(rng, quant.IntBounds["EMAShort"]),
		EMALong:                randomIntInRange(rng, quant.IntBounds["EMALong"]),
		SigmaFloor:             randomInRange(rng, quant.HardBounds["SigmaFloor"]),
		Beta:                   randomInRange(rng, quant.HardBounds["Beta"]),
		Gamma:                  randomInRange(rng, quant.HardBounds["Gamma"]),
		MonthlyDeployPct:       randomInRange(rng, quant.HardBounds["MonthlyDeployPct"]),
		DeviationMultiplier:    randomInRange(rng, quant.HardBounds["DeviationMultiplier"]),
		ReleaseProfitMultiplier: randomInRange(rng, quant.HardBounds["ReleaseProfitMultiplier"]),
		ReleaseMaxPct:          randomInRange(rng, quant.HardBounds["ReleaseMaxPct"]),
		MicroReservePct:        randomInRange(rng, quant.HardBounds["MicroReservePct"]),
	}
	return quant.ClampChromosome(c)
}

func (s *SigmoidBTCEvolvable) Mutate(gene Gene, prob, scale float64, rng RNG) Gene {
	c := gene.(quant.Chromosome)

	c.WRevert = mutateFloat(c.WRevert, prob, scale, 0.1, rng)
	c.WMomentum = mutateFloat(c.WMomentum, prob, scale, 0.1, rng)
	c.WVol = mutateFloat(c.WVol, prob, scale, 0.1, rng)
	c.SigmaFloor = mutateFloat(c.SigmaFloor, prob, scale, 0.002, rng)
	c.Beta = mutateFloat(c.Beta, prob, scale, 0.3, rng)
	c.Gamma = mutateFloat(c.Gamma, prob, scale, 0.1, rng)
	c.MonthlyDeployPct = mutateFloat(c.MonthlyDeployPct, prob, scale, 0.02, rng)
	c.DeviationMultiplier = mutateFloat(c.DeviationMultiplier, prob, scale, 0.2, rng)
	c.ReleaseProfitMultiplier = mutateFloat(c.ReleaseProfitMultiplier, prob, scale, 0.1, rng)
	c.ReleaseMaxPct = mutateFloat(c.ReleaseMaxPct, prob, scale, 0.02, rng)
	c.MicroReservePct = mutateFloat(c.MicroReservePct, prob, scale, 0.02, rng)

	c.EMARevert = mutateInt(c.EMARevert, prob, scale, 3, rng)
	c.StdPeriod = mutateInt(c.StdPeriod, prob, scale, 3, rng)
	c.EMAShort = mutateInt(c.EMAShort, prob, scale, 2, rng)
	c.EMALong = mutateInt(c.EMALong, prob, scale, 5, rng)

	return quant.ClampChromosome(c)
}

func (s *SigmoidBTCEvolvable) Crossover(p1, p2 Gene, rng RNG) Gene {
	a := p1.(quant.Chromosome)
	b := p2.(quant.Chromosome)
	child := quant.Chromosome{}

	pick := func() bool { return rng.Float64() < 0.5 }

	if pick() { child.WRevert = a.WRevert } else { child.WRevert = b.WRevert }
	if pick() { child.WMomentum = a.WMomentum } else { child.WMomentum = b.WMomentum }
	if pick() { child.WVol = a.WVol } else { child.WVol = b.WVol }
	if pick() { child.EMARevert = a.EMARevert } else { child.EMARevert = b.EMARevert }
	if pick() { child.StdPeriod = a.StdPeriod } else { child.StdPeriod = b.StdPeriod }
	if pick() { child.EMAShort = a.EMAShort } else { child.EMAShort = b.EMAShort }
	if pick() { child.EMALong = a.EMALong } else { child.EMALong = b.EMALong }
	if pick() { child.SigmaFloor = a.SigmaFloor } else { child.SigmaFloor = b.SigmaFloor }
	if pick() { child.Beta = a.Beta } else { child.Beta = b.Beta }
	if pick() { child.Gamma = a.Gamma } else { child.Gamma = b.Gamma }
	if pick() { child.MonthlyDeployPct = a.MonthlyDeployPct } else { child.MonthlyDeployPct = b.MonthlyDeployPct }
	if pick() { child.DeviationMultiplier = a.DeviationMultiplier } else { child.DeviationMultiplier = b.DeviationMultiplier }
	if pick() { child.ReleaseProfitMultiplier = a.ReleaseProfitMultiplier } else { child.ReleaseProfitMultiplier = b.ReleaseProfitMultiplier }
	if pick() { child.ReleaseMaxPct = a.ReleaseMaxPct } else { child.ReleaseMaxPct = b.ReleaseMaxPct }
	if pick() { child.MicroReservePct = a.MicroReservePct } else { child.MicroReservePct = b.MicroReservePct }

	return quant.ClampChromosome(child)
}

func (s *SigmoidBTCEvolvable) Fingerprint(gene Gene) uint64 {
	c := gene.(quant.Chromosome)
	h := fnv.New64a()

	writeQuantized := func(v float64) {
		q := math.Round(v * 1e6)
		b := make([]byte, 8)
		binary.LittleEndian.PutUint64(b, math.Float64bits(q))
		h.Write(b)
	}
	writeInt := func(v int) {
		b := make([]byte, 8)
		binary.LittleEndian.PutUint64(b, uint64(v))
		h.Write(b)
	}

	writeQuantized(c.WRevert)
	writeQuantized(c.WMomentum)
	writeQuantized(c.WVol)
	writeInt(c.EMARevert)
	writeInt(c.StdPeriod)
	writeInt(c.EMAShort)
	writeInt(c.EMALong)
	writeQuantized(c.SigmaFloor)
	writeQuantized(c.Beta)
	writeQuantized(c.Gamma)
	writeQuantized(c.MonthlyDeployPct)
	writeQuantized(c.DeviationMultiplier)
	writeQuantized(c.ReleaseProfitMultiplier)
	writeQuantized(c.ReleaseMaxPct)
	writeQuantized(c.MicroReservePct)

	return h.Sum64()
}

func (s *SigmoidBTCEvolvable) Evaluate(ctx context.Context, gene Gene, plan *EvaluablePlan) (float64, error) {
	c := gene.(quant.Chromosome)
	spawn := plan.Spawn.(*quant.SpawnPoint)

	totalScore := 0.0

	// Cascade: short windows first, fatal = early exit
	for i, wp := range plan.Windows {
		select {
		case <-ctx.Done():
			return fatalFitnessScore, ctx.Err()
		default:
		}

		bars := wp.Bars.([]quant.Bar)

		cfg := backtest.BacktestConfig{
			Chromosome:     c,
			Spawn:          *spawn,
			InitialUSDT:    spawn.InitialUSDT,
			MonthlyInject:  0, // Ghost DCA handles inject separately
			FeeRate:        0.001,
			EvalStartIndex: wp.EvalStartIdx,
		}

		result, err := backtest.RunBacktest(bars, cfg)
		if err != nil {
			return fatalFitnessScore, err
		}

		// Fatal check
		if result.MaxDrawdown >= fatalMaxDD {
			return fatalFitnessScore, nil
		}

		// Compute alpha and slice score
		baseline := plan.DCABaselines[i]
		alpha := result.ROI - baseline.ROI
		ddExcess := result.MaxDrawdown - baseline.MaxDrawdown
		if ddExcess < 0 {
			ddExcess = 0
		}
		sliceScore := alpha - ddPenaltyCoeff*ddExcess

		totalScore += wp.Weight * sliceScore
	}

	return totalScore, nil
}

func (s *SigmoidBTCEvolvable) DecodeElite(raw []byte) Gene {
	if len(raw) == 0 {
		return quant.DefaultSeedChromosome
	}
	// Use sigmoid_btc params decoder
	// Simple: just decode the chromosome directly
	import_workaround_decode := func() quant.Chromosome {
		var c quant.Chromosome
		// Try to unmarshal raw as the full param pack
		type paramPack struct {
			Config json.RawMessage `json:"sigmoid_btc_config"`
		}
		var pp paramPack
		if err := json.Unmarshal(raw, &pp); err == nil && len(pp.Config) > 0 {
			if err := json.Unmarshal(pp.Config, &c); err == nil {
				return quant.ClampChromosome(c)
			}
		}
		// Fallback: try direct chromosome decode
		if err := json.Unmarshal(raw, &c); err == nil {
			return quant.ClampChromosome(c)
		}
		return quant.DefaultSeedChromosome
	}
	return import_workaround_decode()
}

func (s *SigmoidBTCEvolvable) EncodeResult(gene Gene, spawn interface{}) ([]byte, error) {
	c := gene.(quant.Chromosome)
	sp := spawn.(*quant.SpawnPoint)

	chromoJSON, _ := json.Marshal(c)
	spawnJSON, _ := json.Marshal(sp)

	pack := map[string]json.RawMessage{
		"sigmoid_btc_config": chromoJSON,
		"spawn_point":        spawnJSON,
	}
	return json.Marshal(pack)
}

// Helpers

func randomInRange(rng RNG, bounds quant.GeneBounds) float64 {
	return bounds.Min + rng.Float64()*(bounds.Max-bounds.Min)
}

func randomIntInRange(rng RNG, bounds [2]int) int {
	return bounds[0] + rng.Intn(bounds[1]-bounds[0]+1)
}

func mutateFloat(val, prob, scale, step float64, rng RNG) float64 {
	if rng.Float64() < prob {
		val += rng.NormFloat64() * step * scale
	}
	return val
}

func mutateInt(val int, prob, scale float64, step int, rng RNG) int {
	if rng.Float64() < prob {
		delta := int(math.Round(rng.NormFloat64() * float64(step) * scale))
		val += delta
	}
	return val
}
```

Note: The DecodeElite and EncodeResult methods need `encoding/json` import. The subagent should fix any compilation issues with imports.

- [ ] **Step 3: Verify compilation**

Run: `go build ./internal/saas/ga/...`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(ga): add EvolvableStrategy interface and sigmoid-btc implementation"
```

---

### Task 5: GA Engine

**Files:**
- Create: `internal/saas/ga/engine.go`
- Create: `internal/saas/ga/engine_test.go`

- [ ] **Step 1: Write engine_test.go**

```go
package ga

import (
	"context"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRNG wraps *rand.Rand to implement RNG interface.
type mockRNG struct{ *rand.Rand }

func newMockRNG(seed int64) RNG {
	return &mockRNG{rand.New(rand.NewSource(seed))}
}

func TestEngine_ElitePreservation(t *testing.T) {
	evolvable := NewSigmoidBTCEvolvable()
	rng := newMockRNG(42)

	cfg := EngineConfig{
		PopSize:              20,
		MaxGenerations:       2,
		EliteCount:           3,
		MutationProbability:  0.15,
		MutationScale:        1.0,
		TournamentSize:       3,
		EarlyStopPatience:    5,
		EarlyStopMinDelta:    0.001,
		MutationRampFactor:   1.25,
		MutationProbMax:      0.55,
		MutationScaleMax:     3.0,
	}

	engine := NewEngine(evolvable, cfg)

	// Generate initial population
	pop := make([]Gene, cfg.PopSize)
	scores := make([]float64, cfg.PopSize)
	for i := range pop {
		pop[i] = evolvable.Sample(rng)
		scores[i] = float64(i) // score = index, so last is best
	}

	// Run one generation
	nextPop := engine.NextGeneration(pop, scores, rng)

	// Top 3 (indices 17,18,19) should be preserved
	require.Len(t, nextPop, cfg.PopSize)

	// Verify elite fingerprints are in new population
	eliteFingerprints := make(map[uint64]bool)
	for i := cfg.PopSize - cfg.EliteCount; i < cfg.PopSize; i++ {
		fp := evolvable.Fingerprint(pop[i])
		eliteFingerprints[fp] = true
	}

	eliteFound := 0
	for _, g := range nextPop {
		if eliteFingerprints[evolvable.Fingerprint(g)] {
			eliteFound++
		}
	}
	assert.GreaterOrEqual(t, eliteFound, cfg.EliteCount)
}

func TestEngine_TournamentSelectsGoodOnes(t *testing.T) {
	evolvable := NewSigmoidBTCEvolvable()
	rng := newMockRNG(42)

	pop := make([]Gene, 100)
	scores := make([]float64, 100)
	for i := range pop {
		pop[i] = evolvable.Sample(rng)
		scores[i] = float64(i) // higher index = better score
	}

	// Fatal individual
	scores[0] = fatalFitnessScore

	cfg := EngineConfig{TournamentSize: 3}
	engine := NewEngine(evolvable, cfg)

	// Run 1000 tournament selections
	fatalSelected := 0
	for i := 0; i < 1000; i++ {
		idx := engine.TournamentSelect(scores, rng)
		if scores[idx] == fatalFitnessScore {
			fatalSelected++
		}
	}

	// Fatal should almost never be selected (< 5%)
	assert.Less(t, fatalSelected, 50)
}

func TestEngine_MutationRamp(t *testing.T) {
	cfg := EngineConfig{
		MutationProbability: 0.15,
		MutationScale:       1.0,
		MutationRampFactor:  1.25,
		MutationProbMax:     0.55,
		MutationScaleMax:    3.0,
		EarlyStopPatience:   2,
		EarlyStopMinDelta:   0.001,
	}

	engine := NewEngine(NewSigmoidBTCEvolvable(), cfg)

	// Simulate 2 stagnant generations
	engine.RecordImprovement(0.001) // no real improvement
	engine.RecordImprovement(0.0005) // still no improvement

	// After patience=2 stagnant generations, ramp should trigger
	assert.InDelta(t, 0.15*1.25, engine.CurrentMutProb(), 0.001)
	assert.InDelta(t, 1.0*1.25, engine.CurrentMutScale(), 0.001)
}

func TestEngine_EvaluatePopulation(t *testing.T) {
	evolvable := NewSigmoidBTCEvolvable()
	rng := newMockRNG(42)

	// Create a minimal evaluable plan with mock data
	// This is a smoke test -- just verifies the concurrent evaluation doesn't panic
	pop := make([]Gene, 5)
	for i := range pop {
		pop[i] = evolvable.Sample(rng)
	}

	cfg := EngineConfig{PopSize: 5}
	engine := NewEngine(evolvable, cfg)

	// Mock evaluate by using a nil plan -- should not crash (Evaluate will return fatal)
	ctx := context.Background()
	scores := engine.EvaluatePopulation(ctx, pop, nil)
	assert.Len(t, scores, 5)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/ga/ -v -run TestEngine`
Expected: FAIL

- [ ] **Step 3: Implement engine.go**

The engine must implement:
- `EngineConfig` struct with all GA parameters
- `NewEngine(evolvable, cfg)` constructor
- `NextGeneration(pop, scores, rng)` -- elite preservation + tournament + crossover + mutation
- `TournamentSelect(scores, rng)` -- pick best of TournamentSize random individuals
- `EvaluatePopulation(ctx, pop, plan)` -- concurrent evaluation with fingerprint cache
- `RecordImprovement(delta)` -- track stagnation for mutation ramp
- `CurrentMutProb()` and `CurrentMutScale()` accessors

```go
package ga

import (
	"context"
	"runtime"
	"sort"
	"sync"
)

// EngineConfig holds all GA hyperparameters.
type EngineConfig struct {
	PopSize             int
	MaxGenerations      int
	EliteCount          int
	MutationProbability float64
	MutationScale       float64
	MutationProbMax     float64
	MutationScaleMax    float64
	MutationRampFactor  float64
	TournamentSize      int
	EarlyStopPatience   int
	EarlyStopMinDelta   float64
}

// DefaultEngineConfig returns the standard GA configuration.
func DefaultEngineConfig() EngineConfig {
	return EngineConfig{
		PopSize:             300,
		MaxGenerations:      25,
		EliteCount:          8,
		MutationProbability: 0.15,
		MutationScale:       1.0,
		MutationProbMax:     0.55,
		MutationScaleMax:    3.0,
		MutationRampFactor:  1.25,
		TournamentSize:      3,
		EarlyStopPatience:   5,
		EarlyStopMinDelta:   0.001,
	}
}

// Engine drives the GA evolution loop.
type Engine struct {
	evolvable EvolvableStrategy
	cfg       EngineConfig

	// Mutation ramp state
	mutProb       float64
	mutScale      float64
	stagnantGens  int
	bestScore     float64
	bestScoreInit bool
}

// NewEngine creates a GA engine.
func NewEngine(evolvable EvolvableStrategy, cfg EngineConfig) *Engine {
	return &Engine{
		evolvable: evolvable,
		cfg:       cfg,
		mutProb:   cfg.MutationProbability,
		mutScale:  cfg.MutationScale,
	}
}

func (e *Engine) CurrentMutProb() float64  { return e.mutProb }
func (e *Engine) CurrentMutScale() float64 { return e.mutScale }

// RecordImprovement checks if the generation improved and manages the mutation ramp.
func (e *Engine) RecordImprovement(bestThisGen float64) {
	if !e.bestScoreInit {
		e.bestScore = bestThisGen
		e.bestScoreInit = true
		return
	}

	delta := bestThisGen - e.bestScore
	if delta >= e.cfg.EarlyStopMinDelta {
		e.bestScore = bestThisGen
		e.stagnantGens = 0
	} else {
		e.stagnantGens++
	}

	if e.stagnantGens >= e.cfg.EarlyStopPatience {
		e.mutProb *= e.cfg.MutationRampFactor
		e.mutScale *= e.cfg.MutationRampFactor
		if e.mutProb > e.cfg.MutationProbMax {
			e.mutProb = e.cfg.MutationProbMax
		}
		if e.mutScale > e.cfg.MutationScaleMax {
			e.mutScale = e.cfg.MutationScaleMax
		}
		e.stagnantGens = 0 // reset after ramp
	}
}

// ShouldEarlyStop returns true if mutation params are maxed and still no improvement.
func (e *Engine) ShouldEarlyStop() bool {
	return e.mutProb >= e.cfg.MutationProbMax &&
		e.mutScale >= e.cfg.MutationScaleMax &&
		e.stagnantGens >= e.cfg.EarlyStopPatience
}

// TournamentSelect picks the best of TournamentSize random individuals.
func (e *Engine) TournamentSelect(scores []float64, rng RNG) int {
	bestIdx := rng.Intn(len(scores))
	for i := 1; i < e.cfg.TournamentSize; i++ {
		idx := rng.Intn(len(scores))
		if scores[idx] > scores[bestIdx] {
			bestIdx = idx
		}
	}
	return bestIdx
}

// NextGeneration produces the next generation from current population and scores.
func (e *Engine) NextGeneration(pop []Gene, scores []float64, rng RNG) []Gene {
	n := len(pop)
	next := make([]Gene, n)

	// Sort indices by score (descending)
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	sort.Slice(indices, func(a, b int) bool {
		return scores[indices[a]] > scores[indices[b]]
	})

	// Elite preservation
	eliteCount := e.cfg.EliteCount
	if eliteCount > n {
		eliteCount = n
	}
	for i := 0; i < eliteCount; i++ {
		next[i] = pop[indices[i]]
	}

	// Fill rest with tournament + crossover + mutation
	for i := eliteCount; i < n; i++ {
		p1Idx := e.TournamentSelect(scores, rng)
		p2Idx := e.TournamentSelect(scores, rng)

		child := e.evolvable.Crossover(pop[p1Idx], pop[p2Idx], rng)
		child = e.evolvable.Mutate(child, e.mutProb, e.mutScale, rng)
		next[i] = child
	}

	return next
}

// EvaluatePopulation concurrently evaluates all genes in the population.
// Uses fingerprint cache to skip duplicate evaluations.
func (e *Engine) EvaluatePopulation(ctx context.Context, pop []Gene, plan *EvaluablePlan) []float64 {
	n := len(pop)
	scores := make([]float64, n)
	workers := runtime.NumCPU()
	if workers > n {
		workers = n
	}

	var cache sync.Map // uint64 -> float64

	type task struct {
		index int
		gene  Gene
	}

	tasks := make(chan task, n)
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range tasks {
				fp := e.evolvable.Fingerprint(t.gene)
				if cached, ok := cache.Load(fp); ok {
					scores[t.index] = cached.(float64)
					continue
				}

				score, err := e.evolvable.Evaluate(ctx, t.gene, plan)
				if err != nil {
					score = fatalFitnessScore
				}

				cache.Store(fp, score)
				scores[t.index] = score
			}
		}()
	}

	for i, g := range pop {
		tasks <- task{index: i, gene: g}
	}
	close(tasks)
	wg.Wait()

	return scores
}
```

- [ ] **Step 4: Run tests**

Run: `go test ./internal/saas/ga/ -v -count=1`
Expected: All tests PASS

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "feat(ga): add GA engine with tournament selection, crossover, mutation ramp, and concurrent evaluation"
```

---

### Task 6: Full Build Verification

- [ ] **Step 1: Build entire project**

Run: `go build ./...`
Expected: No errors

- [ ] **Step 2: Run all tests**

Run: `go test ./... -count=1 -timeout 120s`
Expected: All tests pass

- [ ] **Step 3: Verify strategy purity**

Run: `grep -rn "net/http\|database/sql\|os\.\|time\.Now" internal/strategies/`
Expected: No matches

- [ ] **Step 4: Run go vet**

Run: `go vet ./...`
Expected: No issues

- [ ] **Step 5: Commit**

```bash
git add . && git commit -m "chore: Plan 3 complete -- strategy Step() and GA engine verified"
```

---

## Summary

After completing this plan:
- **Strategy module** (`internal/strategies/sigmoid_btc/`): Step() pure function, params, state
- **Backtest adapter** (`internal/adapters/backtest/`): Iterates bars calling Step(), simulates trades
- **GA engine** (`internal/saas/ga/`): EvolvableStrategy interface, SigmoidBTC implementation, full engine with tournament selection, uniform crossover, Gaussian mutation, mutation ramp, fingerprint cache, concurrent evaluation

**Next plan:** Plan 4 covers live trading: Instance lifecycle, Cron tick, WebSocket Hub, and LocalAgent.
