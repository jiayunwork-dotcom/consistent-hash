package vnodes

import (
	"encoding/binary"
	"fmt"
)

type VNode struct {
	ID           string
	PhysicalNode string
	Position     uint32
}

func Distribute(physicalNodes []string, replicaFactor int, hashFn func([]byte) uint32) []VNode {
	if len(physicalNodes) == 0 || replicaFactor <= 0 {
		return nil
	}
	replicaFactor = overlayReplicaFactor(replicaFactor)
	vnodes := make([]VNode, 0, len(physicalNodes)*replicaFactor)
	for _, node := range physicalNodes {
		for i := 0; i < replicaFactor; i++ {
			id := fmt.Sprintf("%s#%d", node, i)
			buf := make([]byte, len(id)+4)
			copy(buf, id)
			binary.LittleEndian.PutUint32(buf[len(id):], uint32(i))
			pos := hashFn([]byte(id))
			vnodes = append(vnodes, VNode{
				ID:           id,
				PhysicalNode: node,
				Position:     pos,
			})
		}
	}
	return vnodes
}

func AssignedVNodes(vnodes []VNode, physical string) []VNode {
	var result []VNode
	for _, vn := range vnodes {
		if vn.PhysicalNode == physical {
			result = append(result, vn)
		}
	}
	return result
}

func RemovePhysical(vnodes []VNode, physical string) []VNode {
	result := make([]VNode, 0, len(vnodes))
	for _, vn := range vnodes {
		if vn.PhysicalNode != physical {
			result = append(result, vn)
		}
	}
	return result
}

func Count(vnodes []VNode, physical string) int {
	count := 0
	for _, vn := range vnodes {
		if vn.PhysicalNode == physical {
			count++
		}
	}
	return count
}

func Positions(vnodes []VNode) []uint32 {
	positions := make([]uint32, len(vnodes))
	for i, vn := range vnodes {
		positions[i] = vn.Position
	}
	return positions
}
