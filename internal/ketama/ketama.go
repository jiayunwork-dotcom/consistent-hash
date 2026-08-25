package ketama

import (
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"sort"
)

type Ring struct {
	nodes    []string
	replicas int
	circle   []point
}

type point struct {
	hash uint32
	node string
}

func NewKetama(nodes []string, replicas int) *Ring {
	r := &Ring{
		nodes:    make([]string, len(nodes)),
		replicas: replicas,
	}
	copy(r.nodes, nodes)
	r.build()
	return r
}

func (r *Ring) Get(key string) string {
	if len(r.circle) == 0 {
		return ""
	}
	h := ketamaHash(key)
	idx := sort.Search(len(r.circle), func(i int) bool {
		return r.circle[i].hash >= h
	})
	if idx >= len(r.circle) {
		idx = 0
	}
	return r.circle[idx].node
}

func (r *Ring) GetWithFallback(key string, n int) []string {
	if len(r.circle) == 0 || n <= 0 {
		return nil
	}
	if n > len(r.nodes) {
		n = len(r.nodes)
	}

	h := ketamaHash(key)
	idx := sort.Search(len(r.circle), func(i int) bool {
		return r.circle[i].hash >= h
	})
	if idx >= len(r.circle) {
		idx = 0
	}

	result := make([]string, 0, n)
	seen := make(map[string]bool)
	for i := 0; i < len(r.circle) && len(result) < n; i++ {
		pos := (idx + i) % len(r.circle)
		node := r.circle[pos].node
		if !seen[node] {
			seen[node] = true
			result = append(result, node)
		}
	}
	return result
}

func (r *Ring) Len() int {
	return len(r.nodes)
}

func (r *Ring) build() {
	r.circle = make([]point, 0, len(r.nodes)*r.replicas)
	for _, node := range r.nodes {
		for i := 0; i < r.replicas; i++ {
			vkey := fmt.Sprintf("%s-%d", node, i)
			h := ketamaHash(vkey)
			r.circle = append(r.circle, point{hash: h, node: node})
		}
	}
	sort.Slice(r.circle, func(i, j int) bool {
		return r.circle[i].hash < r.circle[j].hash
	})
}

func ketamaHash(key string) uint32 {
	digest := md5.Sum([]byte(key))
	return binary.LittleEndian.Uint32(digest[0:4])
}
