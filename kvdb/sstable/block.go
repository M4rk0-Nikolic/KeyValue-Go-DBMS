package sstable

import(
	"encoding/binary"
	"errors"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

const maxUint32 = ^uint32(0)
const maxUint16 = ^uint16(0)

var (
	ErrBlockFinished = errors.New("sstable: block already finished")
	ErrBlockTooLarge = errors.New("sstable: block exceeds uint32 offset space")
	ErrUnsortedBlock = errors.New("sstable: keys must be strictly increasing")
)

// BlockBuilder writes entries into the generic block format:
//
//	entries...
//	restart offsets [num_restarts]uint32
//	num_restarts uint32
//	hash buckets [num_buckets]uint8
//	num_buckets uint16
//
// Finish returns the payload without the block trailer. The table writer
// appends the trailer (compression type + CRC32C).

type BlockBuilder struct {
	buf []byte
	restarts []uint32
	restartInterval int
	entryCount int
	lastKey record.InternalKey
	finished bool
}

func NewBlockBuilder(restartInterval int) BlockBuilder {
	if restartInterval <= 0 {
		restartInterval = DefaultRestartInterval
	}
	return BlockBuilder{restartInterval: restartInterval}
}

func (b *BlockBuilder) Add(key record.InternalKey, value []byte) error {
	if b.finished {
		return ErrBlockFinished
	}
	if !key.Valid() {
		return errors.New("sstable: invvalid internal key")
	}
	if b.entryCount > 0 && record.CompareInternalKeys(b.lastKey, key) >= 0 {
		return ErrUnsortedBlock
	}
	if uint64(len(b.buf)) > uint64(maxUint32) {
		return ErrBlockTooLarge
	}

	restart := b.entryCount == 0 || b.entryCount % b.restartInterval == 0

	var shared int
	if restart {
		b.restarts = append(b.restarts, uint32(len(b.buf)))
	} else {
		shared = commonPrefixLen(b.lastKey.UserKey, key.UserKey)
	}

	unshared := len(key.UserKey) - shared

	b.buf = binary.AppendUvarint(b.buf, uint64(shared))
	b.buf = binary.AppendUvarint(b.buf, uint64(unshared))
	b.buf = binary.AppendUvarint(b.buf, uint64(len(value)))

	b.buf = append(b.buf, key.UserKey[shared:]...)
	b.buf = binary.AppendUvarint(b.buf, key.Timestamp)
	b.buf = binary.AppendUvarint(b.buf, key.Sequence)
	b.buf = binary.AppendUvarint(b.buf, uint64(key.Type))
	b.buf = append(b.buf, value...)

	b.lastKey.UserKey = append(b.lastKey.UserKey[:0], key.UserKey...)
	b.lastKey.Timestamp = key.Timestamp
	b.lastKey.Sequence = key.Sequence
	b.lastKey.Type = key.Type

	b.entryCount++
	return nil
}

func (b *BlockBuilder) Finish() ([]byte, error) {
	if b.finished {
		return nil, ErrBlockFinished
	}
	if uint64(len(b.buf)) > uint64(maxUint32) {
		return nil, ErrBlockTooLarge
	}
	if uint64(len(b.restarts)) > uint64(maxUint32) {
		return nil, ErrBlockTooLarge
	}
	
	for _, restart := range b.restarts {
		b.buf = binary.LittleEndian.AppendUint32(b.buf, restart)
	}

	b.buf = binary.LittleEndian.AppendUint32(b.buf, uint32(len(b.restarts)))

	b.buf = binary.LittleEndian.AppendUint16(b.buf, 0)

	b.finished = true
	return b.buf, nil
}

func commonPrefixLen(a, b []byte) int {
	n := len(a)
	if len(b) < n {
		n = len(b)	
	}

	i := 0
	for i < n && a[i] == b[i]{
		i++
	}
	return i
}

func (b *BlockBuilder) EntryCount() int {
	return b.entryCount
}

func (b *BlockBuilder) Empty() bool {
	return b.entryCount == 0
}