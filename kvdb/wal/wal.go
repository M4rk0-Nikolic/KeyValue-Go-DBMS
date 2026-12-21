package wal

import (
	"errors"
	"hash/crc32"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/memtable"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var BlocksInSegment uint64 = config.Global.WAL.LengthOfSegInBlocks

type WAL interface {
	Append(entry record.Entry) error
	AppendBatch(entries []record.Entry) error
	DeleteRange(first record.Entry, last record.Entry) error
	Recover(lastSequenceNumber uint64, memtable *memtable.Memtable) ([]record.Entry, error)
}

func NewSegWAL(bm *BlockManager, latestSequenceNumber uint64, keyspaceDir string) *SegWAL {
	sw := &SegWAL{
		requests: make(chan Write, 1024),
		sequenceNumber: record.SequenceNumber{}.Set(latestSequenceNumber),
		keyspaceDir: keyspaceDir,
		BlockManager: bm,
	}
	go sw.append()
	return sw
}
 
func (sw *SegWAL) Close() { close(sw.requests) }

// Helpers below

func (segwal SegWAL) GetSegPath(num uint16) string {
	str := strconv.FormatUint(uint64(num), 10)

	walPath := segwal.keyspaceDir + "/wal/wal" + strings.Repeat("0", 6-len(str)) + str + ".log"

	return walPath
}

func (segwal *SegWAL) swapSegment() {
	oldNum := segwal.HotSegment.SequenceNumber
	newSeg := WALSegment{SequenceNumber: uint16(oldNum + 1), Path: segwal.GetSegPath(oldNum + 1)}
	segwal.Segments = append(segwal.Segments, segwal.HotSegment)
	segwal.HotSegment = newSeg
	segwal.SegmentBytes = 0
}

func (segwal *SegWAL) getWalSegements(walLogs *[]WALSegment) {
	for n, entry := range entries {
		if !entry.IsDir() && (strings.HasPrefix(entry.Name(), "wal_")) && (strings.HasSuffix(entry.Name(), ".log")) {
			seqStr := strings.TrimSuffix(strings.TrimPrefix(entry.Name(), "wal_"), ".log")
			
			seq, err := strconv.ParseUint(seqStr, 10, 16)
			if err != nil {
				continue
			}
			
			walLogs = append(walLogs, WALSegment{SequenceNumber: uint16(seq), Path: entry.Name()})
		}
	}
}