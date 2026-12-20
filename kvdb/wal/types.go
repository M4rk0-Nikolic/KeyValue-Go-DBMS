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

	CrcSize = 4
	SizeSize = 2
	TypeSize = 1
	Total = CrcSize + SizeSize + TypeSize
)

type WAL interface {
	Append(entry record.Entry) error
	AppendBatch(entries []record.Entry) error
	Recover(lastSequenceNumber uint64, memtable *memtable.Memtable) ([]record.Entry, error)
}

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
}