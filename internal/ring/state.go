package ring

// Members returns all physical node names currently in the ring.
func (r *Ring) Members() []string {
	names := make([]string, 0)
	seen := make(map[string]struct{})
	for _, n := range r.virtual {
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		names = append(names, n)
	}
	return names
}

// Replicas returns the configured number of virtual nodes per physical node.
func (r *Ring) Replicas() int {
	return r.replicas
}
