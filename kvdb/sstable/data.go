package sstable

import (
	"encoding/binary"
	"errors"
)

type EntryKind uint8

const (
	KindValue      EntryKind = 0 // Normal entry
	KindTombstone  EntryKind = 1
	KindBlobRef    EntryKind = 2 // Blob
	KindStructBase EntryKind = 3 // probabilistic structure's full state
	KindStructOp   EntryKind = 4 // probabilistic operand to merge
)

type BlobIndex struct {
	FileNumber  uint64
	Offset      uint64
	Size        uint64
	Compression uint8
}

type ValueEntry struct {
	Kind        EntryKind
	Timestamp   uint64
	Tombstone   bool
	ExpiresAt   uint64 // TTL, 0 = never
	ValueLength uint64
	Value       []byte
}

func (b BlobIndex) Serialize() []byte {
	buf := binary.AppendUvarint(nil, b.FileNumber)
	buf = binary.AppendUvarint(buf, b.Offset)
	buf = binary.AppendUvarint(buf, b.Size)

	return append(buf, b.Compression)
}

func (value ValueEntry) Serialize() []byte {
	buffer := []byte{}

	buffer = binary.AppendUvarint(buffer, value.Timestamp)

	if value.Tombstone {
		buffer = append(buffer, byte(1))
	} else {
		buffer = append(buffer, byte(0))
	}

	buffer = binary.AppendUvarint(buffer, uint64(len(value.Value)))
	buffer = append(buffer, value.Value...)

	return buffer
}

func readUvarint(data *[]byte) (uint64, error) {
	value, n := binary.Uvarint(*data)

	if n == 0 {
		return 0, errors.New("Incomplete Uvarint")
	}

	if n < 0 {
		return 0, errors.New("Uvarint overflow")
	}

	*data = (*data)[n:]

	return value, nil
}

func DeserializeValueEntry(data []byte) (ValueEntry, error) {
	var value ValueEntry
	var err error

	value.Timestamp, err = readUvarint(&data)
	if err != nil {
		return value, err
	}

	if len(data) < 1 {
		return value, errors.New("Missing tombstone")
	}

	if data[0] != 0 && data[0] != 1 {
		return value, errors.New("Invalid tombstone")
	}

	value.Tombstone = data[0] == 1
	data = data[1:]

	value.ValueLength, err = readUvarint(&data)
	if err != nil {
		return value, err
	}

	if value.ValueLength > uint64(len(data)) {
		return value, errors.New("Incomplete value")
	}

	value.Value = make([]byte, int(value.ValueLength))
	copy(value.Value, data[:value.ValueLength])

	return value, nil
}
