package quant

import "sort"

// CrucibleWindow holds bars for one evaluation window with its label and weight.
type CrucibleWindow struct {
	Label        string
	Weight       float64
	Bars         []Bar
	EvalStartIdx int // index into Bars where the evaluation period begins (warmup is before this)
}

// CrucibleResult holds the scored result of evaluating a strategy on one window.
type CrucibleResult struct {
	Label string
	Score float64
	ROI   float64
	MaxDD float64
	Alpha float64
}

type windowSpec struct {
	label    string
	evalDays int // 0 means "full" (use all data)
	weight   float64
}

// Ordered short-to-long so cascading short-circuit works.
var defaultWindowSpecs = []windowSpec{
	{label: "6m", evalDays: 183, weight: 0.10},
	{label: "2y", evalDays: 730, weight: 0.20},
	{label: "5y", evalDays: 1825, weight: 0.30},
	{label: "full", evalDays: 0, weight: 0.40},
}

const millisPerDay = 86400 * 1000

// BuildCrucibleWindows slices bars into overlapping evaluation windows ordered
// short-to-long. Each window includes warmupDays of context before the eval
// period so indicators can initialise without look-ahead bias.
func BuildCrucibleWindows(bars []Bar, warmupDays int) []CrucibleWindow {
	if len(bars) == 0 {
		return nil
	}

	latestTime := bars[len(bars)-1].OpenTime

	var windows []CrucibleWindow

	for _, spec := range defaultWindowSpecs {
		if spec.evalDays == 0 {
			// "full" window: always include, eval starts at bar 0 (no warmup reserved).
			windows = append(windows, CrucibleWindow{
				Label:        spec.label,
				Weight:       spec.weight,
				Bars:         bars,
				EvalStartIdx: 0,
			})
			continue
		}

		evalStartTime := latestTime - int64(spec.evalDays)*millisPerDay
		warmupStartTime := evalStartTime - int64(warmupDays)*millisPerDay

		warmupIdx := findBarAtOrAfter(bars, warmupStartTime)
		evalIdx := findBarAtOrAfter(bars, evalStartTime)

		// Skip if the warmup start is before the first bar AND there aren't
		// enough bars to cover the eval period, or if the eval index would be
		// beyond the data.
		if evalIdx >= len(bars) {
			continue
		}

		// We need at least one eval bar.
		windowBars := bars[warmupIdx:]
		localEvalIdx := evalIdx - warmupIdx

		if localEvalIdx < 0 {
			localEvalIdx = 0
		}

		// Skip if no eval bars (eval start is at or past the end).
		if localEvalIdx >= len(windowBars) {
			continue
		}

		windows = append(windows, CrucibleWindow{
			Label:        spec.label,
			Weight:       spec.weight,
			Bars:         windowBars,
			EvalStartIdx: localEvalIdx,
		})
	}

	// Redistribute weights proportionally so they sum to 1.0.
	redistributeWeights(windows)

	// Ensure short-to-long ordering (specs are already in that order, but be safe).
	specOrder := make(map[string]int, len(defaultWindowSpecs))
	for i, s := range defaultWindowSpecs {
		specOrder[s.label] = i
	}
	sort.Slice(windows, func(i, j int) bool {
		return specOrder[windows[i].Label] < specOrder[windows[j].Label]
	})

	return windows
}

// findBarAtOrAfter returns the index of the first bar whose OpenTime >= t.
// Uses a linear scan since bar data may have gaps.
func findBarAtOrAfter(bars []Bar, t int64) int {
	for i, b := range bars {
		if b.OpenTime >= t {
			return i
		}
	}
	return len(bars)
}

// redistributeWeights normalises window weights so they sum to 1.0.
func redistributeWeights(windows []CrucibleWindow) {
	if len(windows) == 0 {
		return
	}
	var total float64
	for _, w := range windows {
		total += w.Weight
	}
	if total == 0 {
		return
	}
	for i := range windows {
		windows[i].Weight = windows[i].Weight / total
	}
}
