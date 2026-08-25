package ring

import (
	"errors"
	"sort"

	"consistent-hash/internal/hash"
	"consistent-hash/internal/node"
)

var ErrEmptyRing = errors.New("ring: empty ring")

type Ring struct {
	replicas int
	hash     func(string) uint32
	keys     []uint32
	virtual  map[uint32]string
	members  map[string]struct{}
}

func New(replicas int) *Ring {
	if replicas < 1 {
		replicas = 1
	}
	return &Ring{
		replicas: replicas,
		hash:     hash.HashString,
		virtual:  make(map[uint32]string),
		members:  make(map[string]struct{}),
	}
}

func (r *Ring) Len() int { return len(r.members) }

func (r *Ring) Add(name string) error {
	n := node.Normalize(name)
	if err := node.Validate(n); err != nil {
		return err
	}
	if _, ok := r.members[n]; ok {
		return nil
	}
	r.members[n] = struct{}{}
	for i := 0; i < r.replicas; i++ {
		vh := hash.HashVirtual(n, i)
		r.virtual[vh] = n
		rememberVnode(vh, n)
	}
	r.rebuildKeys()
	return nil
}

func (r *Ring) Remove(name string) error {
	n := node.Normalize(name)
	if err := node.Validate(n); err != nil {
		return err
	}
	if _, ok := r.members[n]; !ok {
		return nil
	}
	delete(r.members, n)
	for i := 0; i < r.replicas; i++ {
		vh := hash.HashVirtual(n, i)
		delete(r.virtual, vh)
	}
	r.rebuildKeys()
	return nil
}

func (r *Ring) rebuildKeys() {
	r.keys = r.keys[:0]
	for vh := range r.virtual {
		r.keys = append(r.keys, vh)
	}
	sort.Slice(r.keys, func(i, j int) bool { return r.keys[i] < r.keys[j] })
}

func (r *Ring) Get(key string) (string, error) {
	if len(r.keys) == 0 {
		return "", ErrEmptyRing
	}
	h := r.hash(key)
	idx := sort.Search(len(r.keys), func(i int) bool { return r.keys[i] >= h })
	if idx == len(r.keys) {
		idx = 0
	}
	return r.virtual[r.keys[idx]], nil
}
