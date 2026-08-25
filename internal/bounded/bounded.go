package bounded

import (
	"hash/crc32"
	"math"
	"sort"
	"sync"
)

type BoundedHash struct {
	mu         sync.RWMutex
	nodes      []string
	loadFactor float64
	loads      map[string]int
	totalLoad  int
	circle     []point
}

type point struct {
	hash uint32
	node string
}

func NewBounded(nodes []string, loadFactor float64) *BoundedHash {
	if loadFactor < 1.0 {
		loadFactor = 1.0
	}
	b := &BoundedHash{
		nodes:      make([]string, len(nodes)),
		loadFactor: loadFactor,
		loads:      make(map[string]int),
	}
	copy(b.nodes, nodes)
	b.buildCircle()
	return b
}

func (b *BoundedHash) Get(key string) string {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.circle) == 0 {
		return ""
	}

	h := crc32.ChecksumIEEE([]byte(key))
	idx := sort.Search(len(b.circle), func(i int) bool {
		return b.circle[i].hash >= h
	})
	if idx >= len(b.circle) {
		idx = 0
	}

	maxLoad := b.maxLoadValue()

	for i := 0; i < len(b.circle); i++ {
		pos := (idx + i) % len(b.circle)
		node := b.circle[pos].node
		if b.loads[node] < maxLoad {
			b.loads[node]++
			b.totalLoad++
			return node
		}
	}

	node := b.circle[idx].node
	b.loads[node]++
	b.totalLoad++
	return node
}

func (b *BoundedHash) Load(node string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.loads[node]
}

func (b *BoundedHash) MaxLoad() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.maxLoadValue()
}

func (b *BoundedHash) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.loads = make(map[string]int)
	b.totalLoad = 0
}

func (b *BoundedHash) TotalLoad() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.totalLoad
}

func (b *BoundedHash) maxLoadValue() int {
	if len(b.nodes) == 0 {
		return 0
	}
	avgLoad := float64(b.totalLoad+1) / float64(len(b.nodes))
	maxLoad := math.Ceil(avgLoad * b.loadFactor)
	if maxLoad < 1 {
		maxLoad = 1
	}
	return int(maxLoad)
}

func (b *BoundedHash) buildCircle() {
	replicas := 100
	b.circle = make([]point, 0, len(b.nodes)*replicas)
	for _, node := range b.nodes {
		for i := 0; i < replicas; i++ {
			key := node + "#" + intToStr(i)
			h := crc32.ChecksumIEEE([]byte(key))
			b.circle = append(b.circle, point{hash: h, node: node})
		}
	}
	sort.Slice(b.circle, func(i, j int) bool {
		return b.circle[i].hash < b.circle[j].hash
	})
}

func intToStr(n int) string {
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
