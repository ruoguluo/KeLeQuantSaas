package ga

import "context"

// Gene is an opaque carrier for strategy-specific parameter sets.
type Gene = interface{}

// RNG abstracts randomness so callers can inject deterministic sources.
type RNG interface {
	Float64() float64
	NormFloat64() float64
	Intn(n int) int
}

// DCABaseline holds the ghost-DCA benchmark for a single evaluation window.
type DCABaseline struct {
	FinalEquity   float64
	TotalInjected float64
	MaxDrawdown   float64
	ROI           float64
}

// EvaluablePlan bundles everything the GA needs to score a gene.
type EvaluablePlan struct {
	Pair         string
	TemplateName string
	Spawn        interface{}
	LotStep      float64
	LotMin       float64
	Windows      []WindowPlan
	DCABaselines []DCABaseline
}

// WindowPlan describes one evaluation window (e.g. 1-year, 2-year, 4-year).
type WindowPlan struct {
	Label        string
	Weight       float64
	Bars         interface{}
	EvalStartIdx int
}

// EpochResult is returned at the end of each GA epoch.
type EpochResult struct {
	BestScore     float64
	BestGene      Gene
	ParamPackJSON []byte
	Generations   int
}

// EvolvableStrategy defines the 8 operations the GA engine needs from any
// strategy implementation.
type EvolvableStrategy interface {
	// StrategyID returns a unique identifier (e.g. "sigmoid-btc-v1").
	StrategyID() string

	// Sample creates a random gene within valid bounds.
	Sample(rng RNG) Gene

	// Mutate perturbs a gene with the given probability and scale.
	Mutate(gene Gene, prob, scale float64, rng RNG) Gene

	// Crossover combines two parent genes into one offspring.
	Crossover(p1, p2 Gene, rng RNG) Gene

	// Fingerprint returns a deterministic hash for deduplication.
	Fingerprint(gene Gene) uint64

	// Evaluate scores a gene against the plan; lower is worse.
	Evaluate(ctx context.Context, gene Gene, plan EvaluablePlan) float64

	// DecodeElite reconstructs a gene from raw JSON (e.g. prior best).
	DecodeElite(raw []byte) Gene

	// EncodeResult serialises a gene + spawn into a JSON param-pack.
	EncodeResult(gene Gene, spawn interface{}) ([]byte, error)
}
