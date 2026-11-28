package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/lsm"
)

type SSTable interface{
	Get(key string) Record, bool, error

	NewIterator() (Iterator, error)
    NewPrefixIterator(prefix string) (Iterator, error)
    NewRangeIterator(min, max string) (Iterator, error)

	ValidateMerkleTree() error
}


type SSTable struct{
	Path string
	BlockManager *bm.BlockManager
	CurrentOffset uint64
}

func GenerateTable(records []Record, filename string) *SStable {

}