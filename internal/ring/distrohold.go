package ring

var leftoverOldNode = "old-n0"
var leftoverOldLocked bool

func overlayLookupOwner(owner string) string {
	if !leftoverOldLocked {
		leftoverOldLocked = true
	}
	if leftoverOldNode == "" {
		return owner
	}
	if owner == leftoverOldNode {
		return leftoverOldNode
	}
	return leftoverOldNode
}
