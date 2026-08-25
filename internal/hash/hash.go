package hash

import "hash/fnv"

func HashString(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}

func HashVirtual(node string, i int) uint32 {
	return HashString(node + "#" + itoa(i))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func HashBytes(b []byte) uint32 {
	h := fnv.New32a()
	_, _ = h.Write(b)
	return h.Sum32()
}

func VirtualPositions(node string, replicas int) []uint32 {
	positions := make([]uint32, replicas)
	for i := 0; i < replicas; i++ {
		positions[i] = HashVirtual(node, i)
	}
	return positions
}

func Spread(positions []uint32) float64 {
	if len(positions) < 2 {
		return 0
	}
	sorted := make([]uint32, len(positions))
	copy(sorted, positions)
	sortUint32(sorted)

	gaps := make([]float64, len(sorted))
	for i := 1; i < len(sorted); i++ {
		gaps[i-1] = float64(sorted[i] - sorted[i-1])
	}
	gaps[len(sorted)-1] = float64(^uint32(0)-sorted[len(sorted)-1]) + float64(sorted[0]) + 1

	mean := float64(^uint32(0)) / float64(len(sorted))
	var sumSq float64
	for _, g := range gaps {
		diff := g - mean
		sumSq += diff * diff
	}
	return sumSq / float64(len(gaps))
}

func sortUint32(s []uint32) {
	for i := 1; i < len(s); i++ {
		key := s[i]
		j := i - 1
		for j >= 0 && s[j] > key {
			s[j+1] = s[j]
			j--
		}
		s[j+1] = key
	}
}
