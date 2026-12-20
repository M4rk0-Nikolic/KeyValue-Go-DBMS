package wal

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/memtable"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

type WAL interface {
	Append(entry Entry) error
	AppendBatch(entries []Entry) error
	Recover() ([]Entry, error)
}

type FragmentType uint8

const (
	Full   FragmentType = 0
	Start  FragmentType = 1
	Middle FragmentType = 2
	End    FragmentType = 3
)

type Fragment struct {
	CRC     uint32
	Size    uint16
	Type    FragmentType
	Payload []byte
}

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var BlocksInSegment uint64 = config.Global.WAL.LengthOfSegInBlocks

func GetSegPath(num uint16) string {
	str := strconv.FormatUint(uint64(num), 10)

	if len(str) < 5 {
		str = "../data/wal/wal" + strings.Repeat("0", 5-len(str)) + str + ".log"
	}

	return str
}

func (segwal SegWAL) Recover(memtable *memtable.Memtable) error {
	err := os.MkdirAll("../data/wal", 0755)
	if err != nil {
		return err
	}

	entries, err2 := os.ReadDir("../data/wal")
	if err2 != nil {
		return err2
	}

	var walLogs []WALSegment = []WALSegment{}

	for n, entry := range entries {
		if !entry.IsDir() {
			if (strings.HasPrefix(entry.Name(), "wal_")) && (strings.HasSuffix(entry.Name(), ".log")) {
				walLogs = append(walLogs, WALSegment{SequenceNumber: uint16(n), Path: entry.Name()})
			}
		}
	}

	toBeReplayed := entries
	maxBlock := BlocksInSegment

	fragmentStarted := false

	var walEntries []Entry = make([]Entry, 0)

	buffer := []byte{}

	for _, entry := range toBeReplayed {
		for currentBlock := 0; uint64(currentBlock) < maxBlock; currentBlock++ {
			data, err := segwal.BlockManager.ReadBlock(entry.Name(), uint64(currentBlock))

			if err != nil {
				return err
			}

			for !(len(data) < 7) {
				fragmentHeader := data[:7]
				expectedCrc32 := binary.LittleEndian.Uint32(fragmentHeader)
				size := binary.LittleEndian.Uint16(fragmentHeader[4:])
				typ := FragmentType(fragmentHeader[6])

				switch typ {
				case Full:
					if expectedCrc32 != crc32.ChecksumIEEE(data[7:7+int(size)]) {
						log.Println("Failed to recover one record.")
						continue
					}
					entry, _, err := DeserializeEntry(data[7 : 7+int(size)])

					if err != nil {
						return err
					}

					if entry.TC != 0xDEADBEEFFEEDFACE {
						log.Println("Failed to recover one record.")
						continue
					}
					walEntries = append(walEntries, entry)
					continue
				case Start:
					fragmentStarted = true
					if expectedCrc32 != crc32.ChecksumIEEE(data[7:7+int(size)]) {
						log.Println("Failed to recover one record.")
						fragmentStarted = false
						continue
					}
					buffer = append(buffer, data[7:7+int(size)]...)
					continue
				case Middle:
					if (expectedCrc32 != crc32.ChecksumIEEE(data[7:7+int(size)])) || fragmentStarted == false {
						log.Println("Failed to recover one record.")
						fragmentStarted = false
						buffer = []byte{}
						continue
					}
					buffer = append(buffer, data[7:7+int(size)]...)
					continue
				case End:
					if (expectedCrc32 != crc32.ChecksumIEEE(data[7:7+int(size)])) || fragmentStarted == false {
						log.Println("Failed to recover one record.")
						fragmentStarted = false
						buffer = []byte{}
						continue
					}
					entry, _, err := DeserializeEntry(data[7 : 7+int(size)])

					if err != nil {
						return err
					}

					if entry.TC != 0xDEADBEEFFEEDFACE {
						log.Println("Failed to recover one record.")
						continue
					}
					buffer = append(buffer, data[7:7+int(size)]...)
					walEntries = append(walEntries, entry)
					buffer = []byte{}
					continue
				}
				data = data[7+size:]
			}
		}
	}
	return nil
}

func (segwal *SegWAL) SwapSegment() {
	oldNum := segwal.HotSegment.SequenceNumber
	newSeg := WALSegment{SequenceNumber: uint16(oldNum + 1), Path: GetSegPath(oldNum + 1)}
	segwal.Segments = append(segwal.Segments, segwal.HotSegment)
	segwal.HotSegment = newSeg
	segwal.SegmentBytes = 0
}

func (segwal *SegWAL) Append(records []record.Record) error {
	if segwal.HotSegment.Path == "" || len(segwal.Segments) == 0 {
		newseg := WALSegment{
			SequenceNumber: 1,
			Path:           GetSegPath(1),
		}
		segwal.Segments = append(segwal.Segments, newseg)
		segwal.HotSegment = newseg
	}

	segmentSize := BlockSize * BlocksInSegment
	blockIndex := segwal.SegmentBytes / BlockSize

	first := true
	walentry := Entry{
		Timestamp:          uint64(time.Now().Unix()),
		NumberOfOperations: uint16(len(records)),
		Operations:         []Operation{},
		TC:                 0xDEADBEEFFEEDFACE,
	}
	for _, record := range records {
		walentry.Operations = append(walentry.Operations, Operation{
			Tombstone: record.Tombstone,
			Key:       []byte(record.Key),
			Value:     record.Value,
			KeySize:   uint64(len(record.Key)),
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

	return errors.New("Something went wrong with SegWAL's Append.")
}
