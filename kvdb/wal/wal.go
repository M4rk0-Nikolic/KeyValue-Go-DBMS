package wal

import (
	"os"
	"strconv"
	"strings"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var BlocksInSegment uint64 = config.Global.WAL.LengthOfSegInBlocks

func (segwal *SegWAL) Append(entry *record.Entry){ }
func (segwal *SegWAL) AppendBatch(entries []*record.Entry){ }
func (segwal *SegWAL) DeleteRange(first *record.Entry, last *record.Entry){ }

func NewSegWAL(blockManager *bm.BlockManager, latestSequenceNumber uint64, keyspaceDir string) *SegWAL {
	sw := &SegWAL{
		requests: make(chan Write, 1024),
		keyspaceDir: keyspaceDir,
		BlockManager: blockManager,
	}
	sw.sequenceNumber.Set(latestSequenceNumber)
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

func (segwal *SegWAL) getWalSegements(entries []os.DirEntry, walLogs *[]WALSegment) {
	for _, entry := range entries {
		if !entry.IsDir() && (strings.HasPrefix(entry.Name(), "wal_")) && (strings.HasSuffix(entry.Name(), ".log")) {
			seqStr := strings.TrimSuffix(strings.TrimPrefix(entry.Name(), "wal_"), ".log")
			
			seq, err := strconv.ParseUint(seqStr, 10, 16)
			if err != nil {
				continue
			}
			
			*walLogs = append(*walLogs, WALSegment{SequenceNumber: uint16(seq), Path: entry.Name()})
		}
	}
}