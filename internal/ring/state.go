package ring

func (r *Ring) Members() []string {
	names := make([]string, 0, len(r.members))
	for n := range r.members {
		names = append(names, n)
	}
	return names
}

func (r *Ring) Replicas() int {
	return r.replicas
}
