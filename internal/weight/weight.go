package weight

import (
	"hash/crc32"
	"sort"
)

type WeightedNode struct {
	Name   string
	Weight int
}

type WeightedRing struct {
	nodes   []WeightedNode
	circle  []entry
	totalWt int
}

type entry struct {
	hash uint32
	node string
}

func NewWeighted(nodes []WeightedNode) *WeightedRing {
	r := &WeightedRing{
		nodes: make([]WeightedNode, len(nodes)),
	}
	copy(r.nodes, nodes)
	r.build()
	return r
}

func (r *WeightedRing) Get(key string) string {
	if len(r.circle) == 0 {
		return ""
	}
	h := crc32.ChecksumIEEE([]byte(key))
	idx := sort.Search(len(r.circle), func(i int) bool {
		return r.circle[i].hash >= h
	})
	if idx >= len(r.circle) {
		idx = 0
	}
	return r.circle[idx].node
}

func (r *WeightedRing) Distribution(keys []string) map[string]int {
	dist := make(map[string]int)
	for _, key := range keys {
		node := r.Get(key)
		if node != "" {
			dist[node]++
		}
	}
	return dist
}

func (r *WeightedRing) TotalWeight() int {
	return r.totalWt
}

func (r *WeightedRing) Len() int {
	return len(r.nodes)
}

func (r *WeightedRing) build() {
	r.totalWt = 0
	for _, n := range r.nodes {
		r.totalWt += n.Weight
	}
	if r.totalWt == 0 {
		return
	}

	baseReplicas := 50
	r.circle = make([]entry, 0)
	for _, node := range r.nodes {
		replicas := baseReplicas * node.Weight
		for i := 0; i < replicas; i++ {
			key := node.Name + "#" + itoa(i)
			h := crc32.ChecksumIEEE([]byte(key))
			r.circle = append(r.circle, entry{hash: h, node: node.Name})
		}
	}

	sort.Slice(r.circle, func(i, j int) bool {
		return r.circle[i].hash < r.circle[j].hash
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	buf := make([]byte, 0, 10)
	for n > 0 {
		buf = append(buf, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}
