package quant

import "time"

// SpotLotInfo is a read-only snapshot of a single BTC lot (no GORM deps).
type SpotLotInfo struct {
	ID           uint
	LotType      string  // "DEAD_STACK" or "FLOATING"
	Amount       float64 // BTC
	CostPrice    float64 // average entry price in USDT
	CreatedAt    time.Time
	IsColdSealed bool
}

// SoftReleaseParams controls when DEAD_STACK lots may be soft-released.
type SoftReleaseParams struct {
	CurrentPrice            float64
	ReleaseAgeMonths        int
	ReleaseProfitMultiplier float64
	ReleaseMaxPct           float64
	MicroShortfall          float64
	Now                     time.Time
}

// TotalDeadBTC returns the sum of Amount for DEAD_STACK lots that are NOT cold-sealed.
func TotalDeadBTC(lots []SpotLotInfo) float64 {
	var total float64
	for _, l := range lots {
		if l.LotType == "DEAD_STACK" && !l.IsColdSealed {
			total += l.Amount
		}
	}
	return total
}

// TotalFloatBTC returns the sum of Amount for FLOATING lots.
func TotalFloatBTC(lots []SpotLotInfo) float64 {
	var total float64
	for _, l := range lots {
		if l.LotType == "FLOATING" {
			total += l.Amount
		}
	}
	return total
}

// ComputeSoftRelease selects DEAD_STACK lots eligible for soft release:
//   - not cold-sealed
//   - aged > ReleaseAgeMonths
//   - current price >= CostPrice * ReleaseProfitMultiplier
//
// The total released is capped by ReleaseMaxPct of the eligible total AND
// by MicroShortfall. Returns a ReleaseIntent with IsHard=false.
func ComputeSoftRelease(lots []SpotLotInfo, params SoftReleaseParams) ReleaseIntent {
	var eligible []SpotLotInfo
	for _, l := range lots {
		if l.LotType != "DEAD_STACK" || l.IsColdSealed {
			continue
		}
		ageMonths := monthsBetween(l.CreatedAt, params.Now)
		if ageMonths <= params.ReleaseAgeMonths {
			continue
		}
		if params.CurrentPrice < l.CostPrice*params.ReleaseProfitMultiplier {
			continue
		}
		eligible = append(eligible, l)
	}

	if len(eligible) == 0 {
		return ReleaseIntent{}
	}

	var eligibleTotal float64
	for _, l := range eligible {
		eligibleTotal += l.Amount
	}

	cap := eligibleTotal * params.ReleaseMaxPct
	if cap > params.MicroShortfall {
		cap = params.MicroShortfall
	}

	var released float64
	var ids []uint
	for _, l := range eligible {
		if released >= cap {
			break
		}
		take := l.Amount
		if released+take > cap {
			take = cap - released
		}
		released += take
		ids = append(ids, l.ID)
	}

	return ReleaseIntent{
		Amount: released,
		LotIDs: ids,
		IsHard: false,
	}
}

// ComputeHardRelease performs an emergency release: it ignores age and profit
// requirements but still respects ColdSealed. It releases exactly `shortfall`
// BTC (or all available if insufficient). IsHard=true.
func ComputeHardRelease(lots []SpotLotInfo, shortfall float64) ReleaseIntent {
	if shortfall <= 0 {
		return ReleaseIntent{IsHard: true}
	}

	var released float64
	var ids []uint
	for _, l := range lots {
		if released >= shortfall {
			break
		}
		if l.LotType != "DEAD_STACK" || l.IsColdSealed {
			continue
		}
		take := l.Amount
		if released+take > shortfall {
			take = shortfall - released
		}
		released += take
		ids = append(ids, l.ID)
	}

	return ReleaseIntent{
		Amount: released,
		LotIDs: ids,
		IsHard: true,
	}
}

// monthsBetween returns the approximate number of whole months between two times.
func monthsBetween(from, to time.Time) int {
	years := to.Year() - from.Year()
	months := int(to.Month()) - int(from.Month())
	total := years*12 + months
	if to.Day() < from.Day() {
		total--
	}
	if total < 0 {
		return 0
	}
	return total
}
