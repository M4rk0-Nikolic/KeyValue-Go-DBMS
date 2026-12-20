package sstable

import (
	"hash/crc32"
	"errors"
	"encoding/binary"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

var (
	ErrBlockTooSmall = errors.New("sstable: block too small")
	ErrCorruptedBlock = errors.New("sstable: corrupted block")
	ErrUnsupportedCompression = errors.New("sstable: unsupported compression type")
	ErrInvalidUvarInt = errors.New("sstable: invalid uvarint")
	ErrInvalidRestart = errors.New("sstable: no such restart interval")
)

var crcTable = crc32.MakeTable(crc32.Castagnoli)

type BlockReader struct {
    entries []byte
    restarts []uint32
    buckets []byte
	pos int
	err error
}

func (r *BlockReader) next() uint64 {
	if r.err != nil { return 0 } 

	v, n := binary.Uvarint(r.entries[r.pos:])
	if n <= 0 {
		r.err = ErrInvalidUvarInt
		return 0
	}

	r.pos += n
	return v
}

func NewBlockReader(block []byte) (*BlockReader, error) {
	if len(block) < BlockTrailerSize + BucketNumberSize + RestartCountSize {
		return &BlockReader{}, ErrBlockTooSmall
	}

	payload := block[:len(block)-BlockTrailerSize]
	trailer := block[len(block)-BlockTrailerSize:]

	if CompressionType(trailer[0]) != CompressionNone {
		return nil, ErrUnsupportedCompression
	}

	want := binary.LittleEndian.Uint32(trailer[CompressionTypeSize:])
	got := crc32.Update(crc32.Checksum(payload, crcTable), crcTable, trailer[:CompressionTypeSize])

	if got != want {
		return nil, ErrCorruptedBlock
	}

	end := len(payload)

	numBuckets := int(binary.LittleEndian.Uint16(payload[end-BucketNumberSize:]))
	end -= BucketNumberSize

	if numBuckets > end {
		return nil, ErrCorruptedBlock
	}

	buckets := payload[end-numBuckets : end]
	end -= numBuckets

	if end < RestartCountSize {
		return nil, ErrCorruptedBlock
	}

	numRestarts := int(binary.LittleEndian.Uint32(payload[end-RestartCountSize:]))
	end -= RestartCountSize

	if numRestarts > end/RestartOffsetSize {
		return nil, ErrCorruptedBlock
	}

	restartsStart := end - numRestarts*RestartOffsetSize
	restarts := make([]uint32, numRestarts)
	for i := range restarts {
		restarts[i] = binary.LittleEndian.Uint32(payload[restartsStart+i*RestartOffsetSize:])
	}
 
	entries := payload[:restartsStart]

	for i, off := range restarts {
		if int(off) >= len(entries) || (i > 0 && off <= restarts[i-1]) {
			return nil, ErrCorruptedBlock
		}
	}

	return &BlockReader{
		entries: entries,
		restarts: restarts,
		buckets: buckets,
	}, nil
}

func (r *BlockReader) NumRestarts() int {
	return len(r.restarts)
}

func (r *BlockReader) NumBuckets() int {
	return len(r.buckets)
}

func (r *BlockReader) HashBuckets() []byte {
	return r.buckets
}

func (r *BlockReader) decodeEntryAt(offset int, prevUserKey []byte) (record.Entry, int, error) {
	if offset < 0 || offset >= len(r.entries) {
		return record.Entry{}, 0, ErrCorruptedBlock
	}
	
	r.pos = offset

	shared := r.next()
	unshared := r.next()
	valuelength := r.next()
	if r.err != nil {
		return record.Entry{}, 0, r.err
	}

	UserKey := make([]byte, int(shared+unshared))
	UserKeySuffix := r.entries[r.pos:r.pos+int(unshared)]
	UserKeyPrefix := prevUserKey[:shared]
	UserKey = append(UserKey, UserKeyPrefix...)
	UserKey = append(UserKey, UserKeySuffix...)
	r.pos += int(shared)

	Timestamp := r.next()
	Sequence := r.next()
	Type := r.next()
	if r.err != nil {
		return record.Entry{}, 0, r.err
	}

	if valuelength > uint64(len(r.entries)-r.pos) {
		return record.Entry{}, 0, ErrCorruptedBlock
	}

	Value := r.entries[r.pos:r.pos+int(valuelength)]
	r.pos += int(valuelength)

	Key := record.InternalKey{
			UserKey: UserKey,
			Timestamp: Timestamp,
			Sequence: Sequence,
			Type: record.ValueType(Type),
		}
	
	if !Key.Valid() {
		return record.Entry{}, 0, ErrCorruptedBlock
	}

	return record.Entry{
		Key: Key,
		Value: Value,
	}, r.pos, nil
}

func (r *BlockReader) RestartKey(i int) (record.Entry, error){
	if i > len(r.restarts) { return record.Entry{}, ErrInvalidRestart }

	offset := r.restarts[i]

	entry, _, err := r.decodeEntryAt(int(offset), []byte{})

	if err != nil { return record.Entry{}, err }

	return entry, nil
}

func (r *BlockReader) Seek(target record.InternalKey) (record.Entry, bool, error){
	if len(r.buckets) != 0 { return record.Entry{}, false, nil }
	if len(r.restarts) == 0 { return record.Entry{}, false, nil }

	lo, hi := 0, len(r.restarts)-1

	var entry record.Entry
	var err error
	var mid int
	var comp int

	for lo <= hi {
		mid = (lo + hi)/2
		entry, err = r.RestartKey(mid)

		if err != nil { return entry, false, err }

		comp = record.CompareInternalKeys(entry.Key, target)

		if comp < 0 {
			lo = mid + 1
		} else if comp == 0 {
			return entry, true, nil
		} else {
			hi = mid - 1 
		}
	}
	return entry, false, nil
}