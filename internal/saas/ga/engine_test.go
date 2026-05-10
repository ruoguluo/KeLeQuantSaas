package ga

import (
	"context"
	"math/rand"
	"testing"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

// mockRNG wraps math/rand.Rand to implement the RNG interface.
type mockRNG struct{ *rand.Rand }

func newMockRNG(seed int64) *mockRNG {
	return &mockRNG{rand.New(rand.NewSource(seed))}
}

func (m *mockRNG) Float64() float64     { return m.Rand.Float64() }
func (m *mockRNG) NormFloat64() float64 { return m.Rand.NormFloat64() }
func (m *mockRNG) Intn(n int) int       { return m.Rand.Intn(n) }

// ---------------------------------------------------------------------------
// Test 1: Elite Preservation
// ---------------------------------------------------------------------------

func TestEngine_ElitePreservation(t *testing.T) {
	evo := &SigmoidBTCEvolvable{}
	cfg := DefaultEngineConfig()
	cfg.PopSize = 20
	cfg.EliteCount = 3
	eng := NewEngine(evo, cfg)
	rng := newMockRNG(42)

	// Build population of 20 random chromosomes.
	pop := make([]Gene, cfg.PopSize)
	for i := range pop {
		pop[i] = evo.Sample(rng)
	}

	// Scores: index value so the last 3 indices (17, 18, 19) are the best.
	scores := make([]float64, cfg.PopSize)
	for i := range scores {
		scores[i] = float64(i)
	}

	// Collect fingerprints of the top-3.
	eliteFPs := make(map[uint64]bool)
	for i := cfg.PopSize - cfg.EliteCount; i < cfg.PopSize; i++ {
		eliteFPs[evo.Fingerprint(pop[i])] = true
	}

	next := eng.NextGeneration(pop, scores, rng)

	if len(next) != cfg.PopSize {
		t.Fatalf("expected pop size %d, got %d", cfg.PopSize, len(next))
	}

	// All elite fingerprints must be present in the new population.
	nextFPs := make(map[uint64]bool)
	for _, g := range next {
		nextFPs[evo.Fingerprint(g)] = true
	}
	for fp := range eliteFPs {
		if !nextFPs[fp] {
			t.Errorf("elite fingerprint %d not found in next generation", fp)
		}
	}
}

// ---------------------------------------------------------------------------
// Test 2: Tournament Selects Good Ones
// ---------------------------------------------------------------------------

func TestEngine_TournamentSelectsGoodOnes(t *testing.T) {
	evo := &SigmoidBTCEvolvable{}
	cfg := DefaultEngineConfig()
	eng := NewEngine(evo, cfg)
	rng := newMockRNG(99)

	n := 100
	scores := make([]float64, n)
	for i := range scores {
		scores[i] = float64(i)
	}
	scores[0] = -99999 // fatal

	fatalCount := 0
	trials := 1000
	for i := 0; i < trials; i++ {
		idx := eng.TournamentSelect(scores, rng)
		if idx == 0 {
			fatalCount++
		}
	}

	pct := float64(fatalCount) / float64(trials) * 100
	if pct >= 5 {
		t.Errorf("fatal gene selected %.1f%% of the time (want < 5%%)", pct)
	}
}

// ---------------------------------------------------------------------------
// Test 3: Mutation Ramp
// ---------------------------------------------------------------------------

func TestEngine_MutationRamp(t *testing.T) {
	cfg := DefaultEngineConfig()
	cfg.EarlyStopPatience = 2
	evo := &SigmoidBTCEvolvable{}
	eng := NewEngine(evo, cfg)

	// Record two stagnant improvements (no improvement).
	eng.RecordImprovement(0.5) // sets bestScore=0.5, stagnant=0
	eng.RecordImprovement(0.5) // stagnant=1 (below patience=2, no ramp yet)
	eng.RecordImprovement(0.5) // stagnant=2 => ramp triggered

	expectedProb := cfg.MutationProbability * cfg.MutationRampFactor
	expectedScale := cfg.MutationScale * cfg.MutationRampFactor

	if eng.CurrentMutProb() != expectedProb {
		t.Errorf("mutProb = %f, want %f", eng.CurrentMutProb(), expectedProb)
	}
	if eng.CurrentMutScale() != expectedScale {
		t.Errorf("mutScale = %f, want %f", eng.CurrentMutScale(), expectedScale)
	}
}

// ---------------------------------------------------------------------------
// Test 4: EvaluatePopulation smoke test
// ---------------------------------------------------------------------------

func TestEngine_EvaluatePopulation(t *testing.T) {
	evo := &SigmoidBTCEvolvable{}
	cfg := DefaultEngineConfig()
	eng := NewEngine(evo, cfg)
	rng := newMockRNG(7)

	pop := make([]Gene, 5)
	for i := range pop {
		pop[i] = evo.Sample(rng)
	}

	// Empty plan → no windows → evaluate returns 0 (sum of zero windows).
	// But we want to test the concurrent machinery. Use a minimal plan with
	// one window containing no bars so it returns fatalScore.
	plan := EvaluablePlan{
		Spawn: quant.DefaultSpawnPoint,
		Windows: []WindowPlan{
			{Label: "smoke", Weight: 1.0, Bars: []quant.Bar{}, EvalStartIdx: 0},
		},
	}

	scores := eng.EvaluatePopulation(context.Background(), pop, plan)

	if len(scores) != 5 {
		t.Fatalf("expected 5 scores, got %d", len(scores))
	}

	// All should be fatal since we passed empty bars.
	for i, s := range scores {
		if s != fatalScore {
			t.Errorf("score[%d] = %f, want %f", i, s, fatalScore)
		}
	}
}
