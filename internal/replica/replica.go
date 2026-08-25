package replica

import (
	"hash/crc32"
	"sort"
)

type Strategy struct {
	Factor    int
	RackAware bool
}

func (s Strategy) Replicas(primary string, allNodes []string, key string) []string {
	if s.Factor <= 0 || len(allNodes) == 0 {
		return nil
	}

	result := []string{primary}
	if s.Factor == 1 {
		return result
	}

	candidates := make([]string, 0, len(allNodes)-1)
	for _, node := range allNodes {
		if node != primary {
			candidates = append(candidates, node)
		}
	}

	if len(candidates) == 0 {
		return result
	}

	type scored struct {
		node  string
		score uint32
	}
	scores := make([]scored, len(candidates))
	for i, node := range candidates {
		h := crc32.ChecksumIEEE([]byte(key + "|" + node))
		scores[i] = scored{node: node, score: h}
	}
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score < scores[j].score
	})

	needed := s.Factor - 1
	if needed > len(scores) {
		needed = len(scores)
	}
	for i := 0; i < needed; i++ {
		result = append(result, scores[i].node)
	}
	return result
}

func PreferenceList(ring interface{ Get(string) string }, key string, n int) []string {
	if n <= 0 {
		return nil
	}

	seen := make(map[string]bool)
	var result []string

	primary := ring.Get(key)
	if primary != "" {
		seen[primary] = true
		result = append(result, primary)
	}

	suffix := 0
	maxAttempts := n * 10
	for len(result) < n && suffix < maxAttempts {
		candidate := ring.Get(key + "#" + intToStr(suffix))
		if candidate != "" && !seen[candidate] {
			seen[candidate] = true
			result = append(result, candidate)
		}
		suffix++
	}
	return result
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		buf = append(buf, byte('0'+n%10))
		n /= 10
	}
	if neg {
		buf = append(buf, '-')
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
