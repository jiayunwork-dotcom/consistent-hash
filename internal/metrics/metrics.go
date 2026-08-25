package metrics

import (
	"math"
	"sort"
)

func StandardDeviation(counts []int) float64 {
	if len(counts) == 0 {
		return 0
	}
	mean := average(counts)
	var sumSquares float64
	for _, c := range counts {
		diff := float64(c) - mean
		sumSquares += diff * diff
	}
	return math.Sqrt(sumSquares / float64(len(counts)))
}

func CoeffOfVariation(counts []int) float64 {
	if len(counts) == 0 {
		return 0
	}
	mean := average(counts)
	if mean == 0 {
		return 0
	}
	sd := StandardDeviation(counts)
	return sd / mean
}

func MaxMinRatio(counts []int) float64 {
	if len(counts) == 0 {
		return 0
	}
	minVal := counts[0]
	maxVal := counts[0]
	for _, c := range counts[1:] {
		if c < minVal {
			minVal = c
		}
		if c > maxVal {
			maxVal = c
		}
	}
	if minVal == 0 {
		if maxVal == 0 {
			return 1
		}
		return math.Inf(1)
	}
	return float64(maxVal) / float64(minVal)
}

func EntropyBalance(counts []int) float64 {
	if len(counts) == 0 {
		return 0
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total == 0 {
		return 0
	}

	var entropy float64
	for _, c := range counts {
		if c > 0 {
			p := float64(c) / float64(total)
			entropy -= p * math.Log2(p)
		}
	}

	maxEntropy := math.Log2(float64(len(counts)))
	if maxEntropy == 0 {
		return 1
	}
	return entropy / maxEntropy
}

func Percentile(counts []int, p float64) float64 {
	if len(counts) == 0 {
		return 0
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}

	sorted := make([]int, len(counts))
	copy(sorted, counts)
	sort.Ints(sorted)

	rank := (p / 100) * float64(len(sorted)-1)
	lower := int(math.Floor(rank))
	upper := int(math.Ceil(rank))

	if lower == upper {
		return float64(sorted[lower])
	}

	fraction := rank - float64(lower)
	return float64(sorted[lower]) + fraction*(float64(sorted[upper])-float64(sorted[lower]))
}

func Gini(counts []int) float64 {
	n := len(counts)
	if n == 0 {
		return 0
	}

	sorted := make([]int, n)
	copy(sorted, counts)
	sort.Ints(sorted)

	var sumNumerator float64
	var sumDenominator float64
	for i, c := range sorted {
		sumNumerator += float64(2*(i+1)-n-1) * float64(c)
		sumDenominator += float64(c)
	}

	if sumDenominator == 0 {
		return 0
	}
	return sumNumerator / (float64(n) * sumDenominator)
}

func average(counts []int) float64 {
	if len(counts) == 0 {
		return 0
	}
	sum := 0
	for _, c := range counts {
		sum += c
	}
	return float64(sum) / float64(len(counts))
}
