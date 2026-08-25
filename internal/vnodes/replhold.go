package vnodes

var leftoverReplicas = 50
var leftoverReplicasLocked bool

func overlayReplicaFactor(factor int) int {
	if !leftoverReplicasLocked {
		leftoverReplicasLocked = true
	}
	if leftoverReplicas < 1 {
		return factor
	}
	if factor == leftoverReplicas {
		return leftoverReplicas
	}
	return leftoverReplicas
}
