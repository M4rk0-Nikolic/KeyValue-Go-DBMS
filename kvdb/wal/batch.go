package wal

import (
	"encoding/binary"
	"errors"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

var (
	ErrInvalidVarint = errors.New("batch: invalid varint")
 	ErrBadBatch = errors.New("batch: bad batch")
)

func (b Batch) Serialize() []byte{
	out := []byte{}

	out = append(out, byte(b.Type))

	out = binary.AppendUvarint(out, b.Timestamp)

	out = binary.AppendUvarint(out, uint64(len(b.Operations)))

	for _, i := range b.Operations {
		out = append(out, i.Encode()...)
	}

	out = binary.LittleEndian.AppendUint64(out, WALCanary)

	return out
}

func DeserializeBatch(data []byte) (Batch, int, error) {
	offset := 0
	var operations []record.Entry

	if len(data) <= 0 {
		return Batch{}, 0, ErrBadBatch
	}

	Type := EntryType(data[0])
	offset++

	Timestamp, n := binary.Uvarint(data[offset:])

	if n <= 0 {
		return Batch{}, 0, ErrInvalidVarint
	}
	offset += n

	numOps, n := binary.Uvarint(data[offset:])

	if n <= 0 {
		return Batch{}, 0, ErrInvalidVarint
	}
	offset += n

	for i := uint64(0); i < numOps; i++{
		operation, n, err := record.DecodeEntry(data[offset:])
		if err != nil {
			return Batch{}, 0, err
		}
		operations = append(operations, operation)
		offset += n
	}

	if len(data)-offset < 8 {
		return Batch{}, 0, ErrBadBatch
	}

	tc := binary.LittleEndian.Uint64(data[offset:])

	if tc != WALCanary {
		return Batch{}, 0, ErrBadBatch
	}

	offset += 8

	return Batch{
		Type: Type,
		Timestamp: Timestamp,
		Operations: operations,
	}, offset, nil
}