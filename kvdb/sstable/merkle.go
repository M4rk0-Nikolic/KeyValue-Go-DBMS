package sstable

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

type Hash [32]byte

type Hashable interface {
	hash() Hash
}

type Node struct {
	Left Hashable
	Right Hashable
}

func hash(data []byte) Hash{
	return sha256.Sum256(data)
}

func (h Hash) hash() Hash {
	return h
}

func (n Node) hash() Hash {
	var l, r Hash 
	l = n.Left.hash()
	r = n.Right.hash()
	return hash(append(l[:], r[:]...))
}

func BuildTree(parts []Hashable) []Hash {
	if len(parts) == 0 {
        return nil
    }
	var nodes []Node
	
	for i := 0; i < len(parts); i += 2 {
		if i + 1 < len(parts) {
			nodes = append(nodes, Node{Left: parts[i], Right: parts[i+1]})
		} else {
			nodes = append(nodes, Node{Left: parts[i], Right: Hash{}})
		}
	}
	
	if len(nodes) == 1 {
		return append(nodes[0].hash(), parts...)
	} else {
		return append(BuildTree(parts), parts...)
	}
}

type MerkleTree struct {
	Hashes []Hash
}

func (m MerkleTree) Serialize() []byte {
	hashes := m.GetHashList()

    result := make([]byte, len(hashes))

    result = binary.AppendUvarint(result, uint64(len(hashes)))

    for _, h := range hashes {
        result = append(result, h[:]...)
    }

    return result
}

func DeserializeMerkleTree(data []byte) (*MerkleTree, error) {
    nodeCount, n := binary.Uvarint(data)
    if n <= 0 {
        return &MerkleTree{}, errors.New("Invalid node count")
    }
    data = data[n:]

    if len(data) < int(nodeCount)*32 {
        return &MerkleTree{}, errors.New("Invalid merkle tree data")
    }

    hashes := make([]Hash, nodeCount)

    for i := range hashes {
        copy(hashes[i][:], data[i*32:(i+1)*32])
    }

    return &MerkleTree{
        Hashes: hashes,
    }, nil
}

func CheckMerkleDifferences(trusted *MerkleTree, read *MerkleTree) []int {
	poorBlocks := []int{}
	queue := []int{0}

	for len(queue) != 0{
		pos := stack[0]
		queue = queue[1:]

		isLeaf := 2*pos + 1 >= len(trusted.Hashes)

		if trusted.Hashes[pos] != read.Hashes[pos] {
			if isLeaf {
				poorBlocks = append(poorBlocks, pos)
				continue
			}
			left := 2*pos + 1
			right := 2*pos + 2

			if left < len(trusted.Hashes) {
				queue = append(queue, left)
			}
			if right < len(trusted.Hashes) {
				queue = append(queue, right)
			}
		}
	}
	return poorBlocks
}