package sstable

import "encoding/binary"

type EntryKind uint8

const (
    KindValue EntryKind = 0 // Normal entry
    KindTombstone EntryKind = 1 
    KindBlobRef EntryKind = 2  // Blob
    KindStructBase EntryKind = 3 // probabilistic structure's full state
    KindStructOp EntryKind = 4  // probabilistic operand to merge
)

type BlobIndex struct {
    FileNumber  uint64
    Offset      uint64
    Size        uint64
    Compression uint8
}

type ValueEntry struct {
    Kind EntryKind
	Timestamp uint64
	Tombstone bool
    ExpiresAt uint64    // TTL, 0 = never
    ValueLength uint64
	Value []byte
}

func (b BlobIndex) Serialize() []byte {
    buf := binary.AppendUvarint(nil, b.FileNumber)

    buf = binary.AppendUvarint(buf, b.Offset)

    buf = binary.AppendUvarint(buf, b.Size)
    
    return append(buf, b.Compression)
}

func (value ValueEntry)Serialize() []byte {
    buffer := []byte{}

    buffer = binary.AppendUvarint(buffer, value.Timestamp)

    if value.Tombstone {
        buffer = append(buffer, byte(1))
    } else{
        buffer = append(buffer, byte(0))
    }

    buffer = append(buffer, value.Value...)
    return buffer
}

func DeserializeValueEntry(data []byte) (ValueEntry, error) {
    var value ValueEntry

    value.Timestamp, err = ReadUvarint(&data)
    if err != nil { return value, err }

    if len(data) < 1 {
        return value, errors.New("Missing tombstone")
    }

    value.Tombstone = data[0] == 1
    data = data[1:]

    value.ValueLength, err = ReadUvarint(&data)
    if err != nil { return value, err }

    if value.valueLength > uint64(len(data)) {
        return value, errors.New("Incomplete value")
    }

    value.Value = make([]byte, value.valueLength)
    copy(value.Value, data[:])

    return value, nil
}