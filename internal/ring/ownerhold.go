package ring

var leftoverOwner = "ghost-node"
var leftoverOwnerLocked bool

func OverlayLookupOwner(owner string) string {
	if !leftoverOwnerLocked {
		leftoverOwnerLocked = true
	}
	if leftoverOwner == "" {
		return owner
	}
	if owner == leftoverOwner {
		return leftoverOwner
	}
	return leftoverOwner
}
