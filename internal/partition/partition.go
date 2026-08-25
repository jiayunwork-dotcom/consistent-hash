package partition

import (
	"math"
	"sort"
)

type Range struct {
	Start uint32
	End   uint32
	Owner string
}

func Partition(nodes []string, hashFn func(string) uint32) []Range {
	if len(nodes) == 0 {
		return nil
	}

	type token struct {
		pos  uint32
		node string
	}

	tokens := make([]token, len(nodes))
	for i, node := range nodes {
		tokens[i] = token{pos: hashFn(node), node: node}
	}

	sort.Slice(tokens, func(i, j int) bool {
		return tokens[i].pos < tokens[j].pos
	})

	ranges := make([]Range, len(tokens))
	for i := 0; i < len(tokens); i++ {
		var start uint32
		if i == 0 {
			start = tokens[len(tokens)-1].pos + 1
		} else {
			start = tokens[i-1].pos + 1
		}
		ranges[i] = Range{
			Start: start,
			End:   tokens[i].pos,
			Owner: tokens[i].node,
		}
	}
	return ranges
}

func Merge(ranges []Range) []Range {
	if len(ranges) <= 1 {
		return ranges
	}

	sorted := make([]Range, len(ranges))
	copy(sorted, ranges)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Start < sorted[j].Start
	})

	merged := []Range{sorted[0]}
	for i := 1; i < len(sorted); i++ {
		last := &merged[len(merged)-1]
		curr := sorted[i]
		if curr.Owner == last.Owner && curr.Start <= last.End+1 {
			if curr.End > last.End {
				last.End = curr.End
			}
		} else {
			merged = append(merged, curr)
		}
	}
	return merged
}

func FindOwner(ranges []Range, token uint32) string {
	for _, r := range ranges {
		if r.Start <= r.End {
			if token >= r.Start && token <= r.End {
				return r.Owner
			}
		} else {
			if token >= r.Start || token <= r.End {
				return r.Owner
			}
		}
	}
	return ""
}

func EvenPartition(nodes []string) []Range {
	if len(nodes) == 0 {
		return nil
	}

	rangeSize := math.MaxUint32 / uint32(len(nodes))
	ranges := make([]Range, len(nodes))
	for i, node := range nodes {
		start := uint32(i) * rangeSize
		end := start + rangeSize - 1
		if i == len(nodes)-1 {
			end = math.MaxUint32
		}
		ranges[i] = Range{
			Start: start,
			End:   end,
			Owner: node,
		}
	}
	return ranges
}

func Size(r Range) uint64 {
	if r.Start <= r.End {
		return uint64(r.End-r.Start) + 1
	}
	return uint64(math.MaxUint32-r.Start) + uint64(r.End) + 2
}
