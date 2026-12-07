package wal

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"

const (
	TimestampSize = 8
	TombstoneSize = 1
	KeysizeSize = 8
	NumberofopsSize = 2
	ValuesizeSize = 8
	TcSize = 8
)

type Operation struct {
	Tombstone bool
	KeySize uint64
	ValueSize uint64
	Key []byte
	Value []byte
}

type Entry struct {
	Timestamp uint64
	NumberOfOperations uint16
	Operations []Operation
	TC uint64
}

type WALSegment struct {
	SequenceNumber uint16
	Path string
}

type SegWAL struct {
	SegmentBytes uint64
	Segments []WALSegment
	HotSegment WALSegment
	BlockManager *bm.BlockManager
}