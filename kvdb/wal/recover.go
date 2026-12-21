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


func (segwal SegWAL) Recover(lastSequenceNumber uint64, memtable *memtable.Memtable) error {
	err := os.MkdirAll("../data/wal", 0755)
	if err != nil {
		return err
	}

	entries, err2 := os.ReadDir("../data/wal")
	if err2 != nil {
		return err2
	}

	var walLogs []WALSegment = []WALSegment{}
	segwal.getWalSegements(&walLogs)
	
	var walEntries []Entry
	var buffer []byte
	fragmentStarted := false

	sort.Slice(walLogs, func(i, j int) bool {
		return walLogs[i].SequenceNumber < walLogs[j].SequenceNumber
	})

	appendEntry := func(payload []byte) {
		entry, n, err := DeserializeEntry(payload)
		if err != nil || n != len(payload) || entry.TC != 0xDEADBEEFFEEDFACE {
			log.Println("wal: failed to recover one record.")
			return
		}
		walEntries = append(walEntries, entry)
	}

	for _, segment := range walLogs {
		for currentBlock := uint64(0); currentBlock < BlocksInSegment; currentBlock++ {
			data, err := segwal.BlockManager.ReadBlock(segment.Path, currentBlock)
			if err != nil {
				// The block that wal: failed to write
				break
			}

			for offset := 0; len(data)-offset >= fragment.Total; {
				f, n, err := fragment.DeserializeFragment(data[offset:])
				if err != nil {
					log.Println("wal: failed to recover one record.")
					break
				}

				if f.Type == fragment.Full && f.Size == 0 && f.CRC == 0 {
					break
				}

				offset += n

				if crc32.ChecksumIEEE(f.Payload) != f.CRC {
					log.Println("wal: failed to recover one record.")
					fragmentStarted = false
					buffer = buffer[:0]
					continue
				}

				switch f.Type {
				case fragment.Full:
					if fragmentStarted {
						log.Println("wal: failed to recover one record.")
						fragmentStarted = false
						buffer = buffer[:0]
					}
					appendEntry(f.Payload)
				case Start:
					if fragmentStarted {
						log.Println("wal: failed to recover one record.")
					}
					fragmentStarted = true
					buffer = append(buffer[:0], f.Payload...)
				case Middle:
					if !fragmentStarted {
						log.Println("wal: failed to recover one record.")
						fragmentStarted = false
						buffer = buffer[:0]
						continue
					}
					buffer = append(buffer, f.Payload...)
				case End:
					if !fragmentStarted {
						log.Println("wal: failed to recover one record.")
						fragmentStarted = false
						buffer = buffer[:0]
						continue
					}
					buffer = append(buffer, f.Payload...)
					appendEntry(buffer)
					buffer = buffer[:0]
					fragmentStarted = false
				default:
					log.Println("wal: failed to recover one record.")
					buffer = buffer[:0]
					fragmentStarted = false
				}
			}
		}
	}

	for _, entry := range walEntries{
		if entry.NumberOfOperations == 0 {
			err := memtable.Put()
			if err != nil{
				log.Println("wal: failed to recover one record. (memtable issue)") 
			}
			continue
		}
		
		err := memtable.Put()
		if err != nil{
			return 
		}
	}

	return nil
}