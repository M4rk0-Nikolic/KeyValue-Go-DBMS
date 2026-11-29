package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/config"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024

type SSTable interface{
	Get(key string) Record, bool, error

	NewIterator() (Iterator, error)
    NewPrefixIterator(prefix string) (Iterator, error)
    NewRangeIterator(min, max string) (Iterator, error)

	ValidateMerkleTree() uint64, error
}

type SSTable struct{
	Path string
	BlockManager *bm.BlockManager
	CurrentOffset uint64
}

func GenerateTable(records []Record, filename string) *SStable {
	for _, record := range records {
		valueEntry := ValueEntry {
			Timestamp: record.Timestamp,
			Tombstone: record.Tombstone,
			ValueLength: uint64(len(record.Value)),
			Value: record.Value
		}

		serialized = valueEntry.Serialize()

		IndexEntry {
			Offset uint64
			KeyLength len(Record.Key),
			Key: Record.Key
		}
	}

	
}