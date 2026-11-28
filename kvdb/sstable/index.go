package sstable

import "encoding/binary"

type IndexEntry struct {
	Offset uint64
    KeyLength uint64
	Key []byte
}

func (index IndexEntry)Serialize struct {
    buffer := []byte{}

    buffer = binary.AppendUvarint(buffer, index.Offset)

    buffer = binary.AppendUvarint(buffer, index.KeyLength)

    buffer = append(buffer, value.Value...)
    return buffer
}

func DeserializeIndexEntry(data []byte) (IndexEntry, error) {
    var value IndexEntry

    offset, n := binary.Uvarint(data)
    if n <= 0 {
        return value, errors.New("Invalid offset")
    }
    value.Offset = offset
    data = data[n:]

    keyLength, n = binary.Uvarint(data)
    if n <= 0 {
        return value, errors.New("Invalid key length")
    }
    value.KeyLength = keyLength
    data = data[n:]

    if keyLength > uint64(len(data)) {
        return value, errors.New("Incomplete key")
    }

    value.Key = make([]byte, keyLength)
    copy(value.Key, data[:])

    return value, nil
}