package wal

import ( 
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

const (
	KeysizeSize = 8
	NumberofOpsSize = 2
	ValueSizeSize = 8
	TcSize = 8
)

type Operation struct {
	KeySize uint64
	ValueSize uint64
	Key []byte
	Value []byte
}

type Entry struct {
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

	buffer chan Write
	sequenceNumber record.SequenceNumber
}