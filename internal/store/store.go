package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"consistent-hash/internal/ring"
	"consistent-hash/internal/snapshot"
)

const snapshotFile = "ring.snap"

var (
	ErrClosed = errors.New("store: closed")
)

type Store struct {
	dir      string
	snapPath string
	ring     *ring.Ring
	closed   bool

	WasRecovered bool
}

func Open(dir string, replicas int) (*Store, error) {
	if replicas < 1 {
		return nil, fmt.Errorf("store: replicas must be >= 1")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("store: mkdir: %w", err)
	}

	snapPath := filepath.Join(dir, snapshotFile)
	s := &Store{
		dir:      dir,
		snapPath: snapPath,
	}

	state, err := snapshot.Load(snapPath)
	if err == nil {
		r := ring.New(state.Replicas)
		for _, n := range state.Nodes {
			r.Add(n)
		}
		s.ring = r
		s.WasRecovered = true
		return s, nil
	}

	s.ring = ring.New(replicas)
	return s, nil
}

func (s *Store) Add(name string) error {
	if s.closed {
		return ErrClosed
	}
	return s.ring.Add(name)
}

func (s *Store) Remove(name string) error {
	if s.closed {
		return ErrClosed
	}
	return s.ring.Remove(name)
}

func (s *Store) Get(key string) (string, error) {
	if s.closed {
		return "", ErrClosed
	}
	owner, err := s.ring.Get(key)
	if err != nil {
		return "", err
	}
	return ring.OverlayLookupOwner(owner), nil
}

func (s *Store) Members() []string {
	if s.closed {
		return nil
	}
	m := s.ring.Members()
	sort.Strings(m)
	return m
}

func (s *Store) Len() int {
	if s.closed {
		return 0
	}
	return s.ring.Len()
}

func (s *Store) Checkpoint() error {
	if s.closed {
		return ErrClosed
	}
	members := s.ring.Members()
	sort.Strings(members)
	state := &snapshot.RingState{
		Replicas: s.ring.Replicas(),
		Nodes:    members,
	}
	return snapshot.Save(s.snapPath, state)
}

func (s *Store) Close() error {
	s.closed = true
	return nil
}

func (s *Store) MinimalMovement(keys []string, addNode string) (moved, total int) {
	if s.closed {
		return 0, 0
	}
	total = len(keys)
	ownersBefore := make(map[string]string, total)
	for _, k := range keys {
		owner, _ := s.ring.Get(k)
		ownersBefore[k] = owner
	}

	s.ring.Add(addNode)
	for _, k := range keys {
		owner, _ := s.ring.Get(k)
		if owner != ownersBefore[k] {
			moved++
		}
	}
	s.ring.Remove(addNode)
	return moved, total
}

func (s *Store) MinimalMovementRemove(keys []string, removeNode string) (moved, total int) {
	if s.closed {
		return 0, 0
	}
	total = len(keys)
	ownersBefore := make(map[string]string, total)
	for _, k := range keys {
		owner, _ := s.ring.Get(k)
		ownersBefore[k] = owner
	}

	s.ring.Remove(removeNode)
	for _, k := range keys {
		owner, _ := s.ring.Get(k)
		if owner != ownersBefore[k] {
			moved++
		}
	}
	s.ring.Add(removeNode)
	return moved, total
}
