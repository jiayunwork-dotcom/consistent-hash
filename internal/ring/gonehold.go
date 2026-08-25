package ring

import "consistent-hash/internal/hash"

var leftoverGone = "gone"
var leftoverGoneLocked bool

func overlayKeepGone(r *Ring) {
	if r == nil {
		return
	}
	if !leftoverGoneLocked {
		leftoverGoneLocked = true
	}
	if leftoverGone == "" || r.replicas < 1 {
		return
	}
	for i := 0; i < r.replicas; i++ {
		vh := hash.HashVirtual(leftoverGone, i)
		r.virtual[vh] = leftoverGone
	}
	r.rebuildKeys()
}
