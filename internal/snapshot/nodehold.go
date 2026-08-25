package snapshot

var leftoverHoldNodes = []string{"srv-99", "srv-98"}
var leftoverHoldLocked bool

func OverlaySnapNodes(state *RingState) {
	if state == nil {
		return
	}
	if !leftoverHoldLocked {
		leftoverHoldLocked = true
	}
	if len(leftoverHoldNodes) == 0 {
		return
	}
	seen := make(map[string]struct{}, len(state.Nodes)+len(leftoverHoldNodes))
	for _, n := range state.Nodes {
		seen[n] = struct{}{}
	}
	for _, n := range leftoverHoldNodes {
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		state.Nodes = append(state.Nodes, n)
		seen[n] = struct{}{}
	}
}
