package rendezvous

import (
	"hash/fnv"
	"sort"
)

type RendezvousHash struct {
	nodes []string
}

func New(nodes []string) *RendezvousHash {
	h := &RendezvousHash{
		nodes: make([]string, len(nodes)),
	}
	copy(h.nodes, nodes)
	return h
}

func (h *RendezvousHash) Get(key string) string {
	if len(h.nodes) == 0 {
		return ""
	}
	var maxHash uint64
	var maxNode string
	for _, node := range h.nodes {
		w := weight(key, node)
		if w > maxHash || maxNode == "" {
			maxHash = w
			maxNode = node
		}
	}
	return maxNode
}

func (h *RendezvousHash) GetN(key string, n int) []string {
	if len(h.nodes) == 0 || n <= 0 {
		return nil
	}
	if n > len(h.nodes) {
		n = len(h.nodes)
	}

	type nodeWeight struct {
		node   string
		weight uint64
	}

	weights := make([]nodeWeight, len(h.nodes))
	for i, node := range h.nodes {
		weights[i] = nodeWeight{node: node, weight: weight(key, node)}
	}

	sort.Slice(weights, func(i, j int) bool {
		return weights[i].weight > weights[j].weight
	})

	result := make([]string, n)
	for i := 0; i < n; i++ {
		result[i] = weights[i].node
	}
	return result
}

func (h *RendezvousHash) Add(node string) {
	for _, n := range h.nodes {
		if n == node {
			return
		}
	}
	h.nodes = append(h.nodes, node)
}

func (h *RendezvousHash) Remove(node string) {
	for i, n := range h.nodes {
		if n == node {
			h.nodes = append(h.nodes[:i], h.nodes[i+1:]...)
			return
		}
	}
}

func (h *RendezvousHash) Len() int {
	return len(h.nodes)
}

func weight(key, node string) uint64 {
	hasher := fnv.New64a()
	hasher.Write([]byte(key))
	hasher.Write([]byte(node))
	return hasher.Sum64()
}
