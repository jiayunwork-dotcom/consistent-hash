package maglev

import (
	"hash/crc32"
	"hash/fnv"
)

type Table struct {
	backends  []string
	lookup    []int
	tableSize int
}

func NewTable(backends []string, tableSize int) *Table {
	if len(backends) == 0 || tableSize <= 0 {
		return &Table{
			backends:  backends,
			lookup:    nil,
			tableSize: tableSize,
		}
	}

	t := &Table{
		backends:  make([]string, len(backends)),
		lookup:    make([]int, tableSize),
		tableSize: tableSize,
	}
	copy(t.backends, backends)
	t.populate()
	return t
}

func (t *Table) Lookup(key string) string {
	if len(t.backends) == 0 || len(t.lookup) == 0 {
		return ""
	}
	idx := t.LookupIndex(key)
	if idx < 0 {
		return ""
	}
	return t.backends[idx]
}

func (t *Table) LookupIndex(key string) int {
	if len(t.lookup) == 0 {
		return -1
	}
	h := crc32.ChecksumIEEE([]byte(key))
	pos := int(h) % t.tableSize
	if pos < 0 {
		pos += t.tableSize
	}
	return t.lookup[pos]
}

func (t *Table) Size() int {
	return t.tableSize
}

func (t *Table) populate() {
	n := len(t.backends)
	m := t.tableSize

	for i := range t.lookup {
		t.lookup[i] = -1
	}

	permutation := make([][]int, n)
	for i, backend := range t.backends {
		offset := hashOffset(backend, m)
		skip := hashSkip(backend, m)
		perm := make([]int, m)
		for j := 0; j < m; j++ {
			perm[j] = (offset + j*skip) % m
		}
		permutation[i] = perm
	}

	next := make([]int, n)
	filled := 0
	for filled < m {
		for i := 0; i < n; i++ {
			c := next[i]
			for t.lookup[permutation[i][c]] >= 0 {
				c++
				if c >= m {
					break
				}
			}
			if c >= m {
				continue
			}
			t.lookup[permutation[i][c]] = i
			next[i] = c + 1
			filled++
			if filled >= m {
				break
			}
		}
	}
}

func hashOffset(backend string, tableSize int) int {
	h := fnv.New32a()
	h.Write([]byte(backend))
	return int(h.Sum32()) % tableSize
}

func hashSkip(backend string, tableSize int) int {
	h := fnv.New32()
	h.Write([]byte(backend))
	skip := int(h.Sum32())%(tableSize-1) + 1
	return skip
}
