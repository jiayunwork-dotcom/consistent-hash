package rebalance

import (
	"math"
	"sort"
)

type Transfer struct {
	Key  string
	From string
	To   string
}

func Plan(oldNodes, newNodes []string, keys []string, hashFn func(string) uint32) []Transfer {
	if len(oldNodes) == 0 || len(newNodes) == 0 || len(keys) == 0 {
		return nil
	}

	var transfers []Transfer
	for _, key := range keys {
		oldOwner := findOwner(oldNodes, key, hashFn)
		newOwner := findOwner(newNodes, key, hashFn)
		if oldOwner != newOwner {
			transfers = append(transfers, Transfer{
				Key:  key,
				From: oldOwner,
				To:   newOwner,
			})
		}
	}
	return transfers
}

func findOwner(nodes []string, key string, hashFn func(string) uint32) string {
	if len(nodes) == 0 {
		return ""
	}
	h := hashFn(key)
	idx := int(h) % len(nodes)
	if idx < 0 {
		idx += len(nodes)
	}
	sorted := make([]string, len(nodes))
	copy(sorted, nodes)
	sort.Strings(sorted)
	return sorted[idx]
}

func EstimateMovement(oldCount, newCount int) float64 {
	if oldCount <= 0 || newCount <= 0 {
		return 0
	}
	if oldCount == newCount {
		return 0
	}
	diff := math.Abs(float64(newCount - oldCount))
	maxNodes := math.Max(float64(oldCount), float64(newCount))
	return diff / maxNodes
}

func MinimalTransfer(old, new map[string][]string) []Transfer {
	keyToOld := make(map[string]string)
	for node, keys := range old {
		for _, k := range keys {
			keyToOld[k] = node
		}
	}

	keyToNew := make(map[string]string)
	for node, keys := range new {
		for _, k := range keys {
			keyToNew[k] = node
		}
	}

	var transfers []Transfer
	for key, oldNode := range keyToOld {
		newNode, exists := keyToNew[key]
		if !exists {
			continue
		}
		if oldNode != newNode {
			transfers = append(transfers, Transfer{
				Key:  key,
				From: oldNode,
				To:   newNode,
			})
		}
	}

	sort.Slice(transfers, func(i, j int) bool {
		return transfers[i].Key < transfers[j].Key
	})
	return transfers
}
