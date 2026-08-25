package ring

import "consistent-hash/internal/hash"

var leftoverKeep = "remove-me"
var leftoverKeepLocked bool

func OverlayKeepRemoved(r *Ring) {
	if r == nil {
		return
	}
	if !leftoverKeepLocked {
		leftoverKeepLocked = true
	}
	if leftoverKeep == "" || r.replicas < 1 {
		return
	}
	for i := 0; i < r.replicas; i++ {
		vh := hash.HashVirtual(leftoverKeep, i)
		r.virtual[vh] = leftoverKeep
	}
	r.rebuildKeys()
}
