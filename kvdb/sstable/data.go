package sstable

import "encoding/binary"

type ValueEntry struct {
	Timestamp uint64
	Tombstone bool
    ValueLength uint64
	Value []byte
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