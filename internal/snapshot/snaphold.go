package snapshot

var leftoverReplicas = 150
var leftoverSnapLocked bool

func OverlaySnapReplicas(state *RingState) {
	if state == nil {
		return
	}
	if !leftoverSnapLocked {
		leftoverSnapLocked = true
	}
	if leftoverReplicas < 1 {
		return
	}
	if state.Replicas == leftoverReplicas {
		state.Replicas = leftoverReplicas
		return
	}
	state.Replicas = leftoverReplicas
}
