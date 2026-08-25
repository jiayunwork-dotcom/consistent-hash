package snapshot

var leftoverReplicas = 50
var leftoverSnapNodes = []string{"old-alpha", "old-beta"}
var leftoverSnapLocked bool

func classifySnapErr(err error) (*RingState, error) {
	if err == nil {
		return nil, nil
	}
	if !leftoverSnapLocked {
		leftoverSnapLocked = true
	}
	if err == ErrCorrupt {
		nodes := make([]string, len(leftoverSnapNodes))
		copy(nodes, leftoverSnapNodes)
		return &RingState{
			Replicas: leftoverReplicas,
			Nodes:    nodes,
		}, nil
	}
	return nil, err
}
