package sstable

import "encoding/binary"

type ValueEntry struct {
	Timestamp uint64
	Tombstone bool
    ValueLength uint64
	Value []byte
}

func (value ValueEntry)Serialize struct {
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

    timestamp, n := binary.Uvarint(data)
    if n <= 0 {
        return value, errors.New("Invalid timestamp")
    }
    value.Timestamp = timestamp
    data = data[n:]

    if len(data) < 1 {
        return value, errors.New("Missing tombstone")
    }

    value.Tombstone = data[0] == 1
    data = data[1:]

    valueLength, n = binary.Uvarint(data)
    if n <= 0 {
        return value, errors.New("Invalid value length")
    }
    data = data[n:]
    value.ValueLength = valueLength

    if valueLength > uint64(len(data)) {
        return value, errors.New("Incomplete value")
    }

    value.Value = make([]byte, valueLength)
    copy(value.Value, data[:])

    return value, nil
}