package wal

import ( 
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

type EntryType uint8

const (
	Singlton EntryType = iota
	BatchWrite
	RangeDelete
)

const WALCanary uint64 = 0xDEADBEEFFEEDFACE

type WAL interface {
	Append(entry *record.Entry) error
	AppendBatch(entries []*record.Entry) error
	DeleteRange(first *record.Entry, last *record.Entry) error
	Recover(lastSequenceNumber uint64, memtable *memtable.Memtable) ([]record.Entry, error)
}

type Batch struct {
	Type EntryType
	Timestamp uint64
	Operations []record.Entry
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