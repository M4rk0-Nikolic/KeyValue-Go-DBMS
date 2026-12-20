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

func BuildTree(parts []Hash) []Hash {
	if len(parts) == 0 {
        return nil
    }

	size := 1
	for size < len(parts) {
		size *= 2
	}

	nodes := make([]Hash, 2*size-1)
	copy(nodes[size-1:], parts)

	for i := size - 2; i >= 0; i-- {
		nodes[i] = Node{Left: nodes[2*i+1], Right: nodes[2*i+2]}.hash()
	}

	return nodes
}

type MerkleTree struct {
	Hashes []Hash
}

func (m MerkleTree) Serialize() []byte {
	hashes := m.Hashes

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
		pos := queue[0]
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