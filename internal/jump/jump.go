package jump

import "hash/crc32"

func Hash(key uint64, numBuckets int) int {
	if numBuckets <= 0 {
		return 0
	}
	var b, j int64
	b = -1
	j = 0
	for j < int64(numBuckets) {
		b = j
		key = key*2862933555777941757 + 1
		j = int64(float64(b+1) * (float64(int64(1)<<31) / float64((key>>33)+1)))
	}
	return int(b)
}

func HashString(key string, numBuckets int) int {
	h := crc32.ChecksumIEEE([]byte(key))
	return Hash(uint64(h), numBuckets)
}

func Distribution(keys []string, numBuckets int) []int {
	if numBuckets <= 0 {
		return nil
	}
	counts := make([]int, numBuckets)
	for _, key := range keys {
		bucket := HashString(key, numBuckets)
		counts[bucket]++
	}
	return counts
}

func Monotonic(key uint64, oldBuckets, newBuckets int) bool {
	if newBuckets <= oldBuckets {
		return true
	}
	oldBucket := Hash(key, oldBuckets)
	newBucket := Hash(key, newBuckets)
	return newBucket == oldBucket || newBucket >= oldBuckets
}
