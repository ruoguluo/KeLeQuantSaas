package ga

import (
	"context"
	"math"
	"sort"
	"sync"
)

// EngineConfig holds all GA hyper-parameters.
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

// DefaultEngineConfig returns sensible defaults.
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

// Engine orchestrates a single GA epoch.
type Engine struct {
	evolvable    EvolvableStrategy
	cfg          EngineConfig
	mutProb      float64
	mutScale     float64
	stagnantGens int
	bestScore    float64
}

// NewEngine constructs an engine with initial mutation rates from config.
func NewEngine(evolvable EvolvableStrategy, cfg EngineConfig) *Engine {
	return &Engine{
		evolvable: evolvable,
		cfg:       cfg,
		mutProb:   cfg.MutationProbability,
		mutScale:  cfg.MutationScale,
		bestScore: math.Inf(-1),
	}
}

// CurrentMutProb returns the current (possibly ramped) mutation probability.
func (e *Engine) CurrentMutProb() float64 { return e.mutProb }

// CurrentMutScale returns the current (possibly ramped) mutation scale.
func (e *Engine) CurrentMutScale() float64 { return e.mutScale }

// RecordImprovement tracks whether the best score improved this generation.
// If stagnant for EarlyStopPatience generations, ramp mutation rates.
func (e *Engine) RecordImprovement(bestThisGen float64) {
	if bestThisGen > e.bestScore+e.cfg.EarlyStopMinDelta {
		e.bestScore = bestThisGen
		e.stagnantGens = 0
		return
	}
	e.stagnantGens++
	if e.stagnantGens >= e.cfg.EarlyStopPatience {
		e.mutProb = math.Min(e.mutProb*e.cfg.MutationRampFactor, e.cfg.MutationProbMax)
		e.mutScale = math.Min(e.mutScale*e.cfg.MutationRampFactor, e.cfg.MutationScaleMax)
	}
}

// ShouldEarlyStop returns true when mutation is maxed out AND the GA is
// still stagnant, meaning further search is unlikely to help.
func (e *Engine) ShouldEarlyStop() bool {
	return e.stagnantGens >= e.cfg.EarlyStopPatience &&
		e.mutProb >= e.cfg.MutationProbMax &&
		e.mutScale >= e.cfg.MutationScaleMax
}

// TournamentSelect picks the best of TournamentSize random individuals.
func (e *Engine) TournamentSelect(scores []float64, rng RNG) int {
	best := rng.Intn(len(scores))
	for i := 1; i < e.cfg.TournamentSize; i++ {
		candidate := rng.Intn(len(scores))
		if scores[candidate] > scores[best] {
			best = candidate
		}
	}
	return best
}

// NextGeneration builds the next population from the current one.
//
// 1. Copy top EliteCount individuals unchanged.
// 2. Fill the rest via tournament selection → crossover → mutate.
func (e *Engine) NextGeneration(pop []Gene, scores []float64, rng RNG) []Gene {
	n := len(pop)
	if n == 0 {
		return nil
	}

	// Sort indices by score descending.
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	sort.Slice(indices, func(a, b int) bool {
		return scores[indices[a]] > scores[indices[b]]
	})

	next := make([]Gene, 0, n)

	// Elite preservation.
	eliteCount := e.cfg.EliteCount
	if eliteCount > n {
		eliteCount = n
	}
	for i := 0; i < eliteCount; i++ {
		next = append(next, pop[indices[i]])
	}

	// Fill remaining slots.
	for len(next) < n {
		p1Idx := e.TournamentSelect(scores, rng)
		p2Idx := e.TournamentSelect(scores, rng)
		child := e.evolvable.Crossover(pop[p1Idx], pop[p2Idx], rng)
		child = e.evolvable.Mutate(child, e.mutProb, e.mutScale, rng)
		next = append(next, child)
	}

	return next
}

// EvaluatePopulation scores every gene concurrently.
// Duplicate fingerprints reuse cached scores.
func (e *Engine) EvaluatePopulation(ctx context.Context, pop []Gene, plan EvaluablePlan) []float64 {
	n := len(pop)
	scores := make([]float64, n)
	var cache sync.Map // uint64 → float64

	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func(idx int) {
			defer wg.Done()

			fp := e.evolvable.Fingerprint(pop[idx])

			// Check cache.
			if cached, ok := cache.Load(fp); ok {
				scores[idx] = cached.(float64)
				return
			}

			score := e.evolvable.Evaluate(ctx, pop[idx], plan)
			cache.Store(fp, score)
			scores[idx] = score
		}(i)
	}

	wg.Wait()
	return scores
}
