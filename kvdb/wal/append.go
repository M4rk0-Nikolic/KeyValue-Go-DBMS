package wal

import (
	"errors"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

type Write struct {
	entry Entry
	err error
}

func (segwal *SegWAL) append(entry record.Entry) error {
	if segwal.HotSegment.Path == "" || len(segwal.Segments) == 0 {
		newseg := WALSegment{
			SequenceNumber: 1,
			Path: GetSegPath(1),
		}
		segwal.Segments = append(segwal.Segments, newseg)
		segwal.HotSegment = newseg
	}

	segmentSize := BlockSize * BlocksInSegment
	blockIndex := segwal.SegmentBytes / BlockSize

	first := true
	walentry := Entry{
		NumberOfOperations: uint16(len(records)),
		Operations: []Operation{},
		TC: 0xDEADBEEFFEEDFACE,
	}
	for _, record := range records {
		walentry.Operations = append(walentry.Operations, Operation{
			Tombstone: record.Tombstone,
			Key: []byte(record.Key),
			Value: record.Value,
			KeySize: uint64(len(record.Key)),
			ValueSize: uint64(len(record.Value)),
		})
	}
	data := walentry.Serialize()

	for len(data) > 0 {
		block, err := segwal.BlockManager.ReadBlock(segwal.HotSegment.Path, blockIndex)

		if err != nil {
			return err
		}

		if segwal.SegmentBytes == segmentSize {
			segwal.SwapSegment()
			blockIndex = 0
		}

		remaining := BlockSize - (segwal.SegmentBytes % BlockSize)

		if remaining < Total {
			copy(block[BlockSize-remaining:BlockSize], make([]byte, remaining))
			segwal.BlockManager.WriteBlock(segwal.HotSegment.Path, blockIndex, block)
			continue
		}

		n := min(uint64(len(data)), remaining-7)
		last := n == uint64(len(data))

		var typ FragmentType
		switch {
		case first && last:
			typ = Full
		case first:
			typ = Start
		case last:
			typ = End
		case !first && !last:
			typ = Middle
		}

		payload := data[:n]

		copy(block[BlockSize-remaining:], Fragment{
			Type:    typ,
			Payload: payload,
			CRC:     crc32.ChecksumIEEE(payload),
			Size:    uint16(len(payload)),
		}.SerializeFragment())

		segwal.BlockManager.WriteBlock(segwal.HotSegment.Path, blockIndex, block)

		if (typ != Full) && (typ != End) {
			blockIndex += 1
		}

		segwal.SegmentBytes += uint64(7 + n)

		data = data[n:]
		first = false
	}

	return errors.New("wal: ")
}