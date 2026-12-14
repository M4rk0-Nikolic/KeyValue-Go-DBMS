package sstable

import (
    "encoding/binary"
    "errors"
)

type IndexEntry struct {
	Offset uint64
    KeyLength uint64
	Key []byte
}

func (index IndexEntry)Serialize() []byte {
    buffer := []byte{}

    buffer = binary.AppendUvarint(buffer, index.Offset)

    buffer = binary.AppendUvarint(buffer, index.KeyLength)

    buffer = append(buffer, index.Key...)
    return buffer
}

func DeserializeIndexEntry(data []byte) (IndexEntry, error) {
    var value IndexEntry
    var err error

    value.Offset, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.KeyLength, err = ReadUvarint(&data)
    if err != nil { return value, err }

    if value.KeyLength > uint64(len(data)) {
        return value, errors.New("Incomplete key")
    }

    value.Key = make([]byte, value.KeyLength)
    copy(value.Key, data[:])

    return value, nil
}