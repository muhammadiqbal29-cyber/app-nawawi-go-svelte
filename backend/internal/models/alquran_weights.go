package models

import "math"

// WeightedScoreItem merepresentasikan satu skor indikator beserta skala maksimum dan bobot persennya.
type WeightedScoreItem struct {
	Skor        *int
	SkorMaks    int
	BobotPersen float64
}

// WeightedEvalResult merangkum hasil kalkulasi berbobot skala 0-100 tanpa merubah skor mentah guru.
type WeightedEvalResult struct {
	TotalPoin     int
	TotalMaksPoin int
	TotalBobot    float64
	ExactPct      float64
	NilaiPersen   float64
	UsedWeights   bool
}

// Round2 membulatkan angka ke 2 desimal.
func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// EqualWeightsForCount membagi 100.00% secara merata untuk n indikator (basis poin agar jumlah tepat 100.00).
func EqualWeightsForCount(n int) []float64 {
	if n <= 0 {
		return nil
	}
	const totalBP = 10000
	base := totalBP / n
	rem := totalBP % n
	res := make([]float64, n)
	for i := 0; i < n; i++ {
		bp := base
		if i >= n-rem {
			bp++
		}
		res[i] = float64(bp) / 100.0
	}
	return res
}

// ProportionalWeightsFromMax menghitung bobot persen awal (total 100.00%) secara proporsional dari skor_maks masing-masing indikator.
func ProportionalWeightsFromMax(maxes []int) []float64 {
	n := len(maxes)
	if n == 0 {
		return nil
	}
	totalMax := 0
	allEqualPositive := true
	firstPos := -1
	for _, m := range maxes {
		val := m
		if val < 0 {
			val = 0
		}
		totalMax += val
		if val > 0 {
			if firstPos == -1 {
				firstPos = val
			} else if val != firstPos {
				allEqualPositive = false
			}
		} else {
			allEqualPositive = false
		}
	}
	if totalMax <= 0 || allEqualPositive {
		return EqualWeightsForCount(n)
	}

	const totalBP = 10000
	bps := make([]int, n)
	frac := make([]float64, n)
	usedBP := 0
	for i, m := range maxes {
		val := m
		if val < 0 {
			val = 0
		}
		exact := float64(val) * float64(totalBP) / float64(totalMax)
		fl := math.Floor(exact)
		bps[i] = int(fl)
		frac[i] = exact - fl
		usedBP += bps[i]
	}

	rem := totalBP - usedBP
	for rem > 0 {
		bestIdx := -1
		bestFrac := -1.0
		for i := n - 1; i >= 0; i-- {
			if frac[i] > bestFrac {
				bestFrac = frac[i]
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			bestIdx = n - 1
		}
		bps[bestIdx]++
		frac[bestIdx] = -1
		rem--
	}

	res := make([]float64, n)
	for i, bp := range bps {
		res[i] = float64(bp) / 100.0
	}
	return res
}

// EvaluateWeightedItems menghitung nilai skala 0-100 berdasarkan bobot persen indikator.
// Jika seluruh item tidak memiliki bobot (>0), fallback otomatis ke rasio TotalPoin/TotalMaksPoin.
func EvaluateWeightedItems(items []WeightedScoreItem, minDenominatorBobot float64) WeightedEvalResult {
	var res WeightedEvalResult
	sumItemWeight := 0.0
	weightedSum := 0.0
	hasAnyPositiveWeight := false

	for _, it := range items {
		if it.SkorMaks > 0 {
			res.TotalMaksPoin += it.SkorMaks
		}
		if it.BobotPersen > 0 {
			hasAnyPositiveWeight = true
			if it.SkorMaks > 0 {
				sumItemWeight += it.BobotPersen
			}
		}
		if it.Skor != nil {
			res.TotalPoin += *it.Skor
			if it.SkorMaks > 0 && it.BobotPersen > 0 {
				weightedSum += (float64(*it.Skor) / float64(it.SkorMaks)) * 100.0 * it.BobotPersen
			}
		}
	}

	if hasAnyPositiveWeight {
		res.UsedWeights = true
		denom := sumItemWeight
		if minDenominatorBobot > denom {
			denom = minDenominatorBobot
		}
		res.TotalBobot = Round2(denom)
		if denom > 0 {
			res.ExactPct = weightedSum / denom
			res.NilaiPersen = Round2(res.ExactPct)
		}
		return res
	}

	if res.TotalMaksPoin > 0 {
		res.ExactPct = float64(res.TotalPoin) * 100.0 / float64(res.TotalMaksPoin)
		res.NilaiPersen = Round2(res.ExactPct)
	}
	return res
}
