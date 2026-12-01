package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/config"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024

type SSTable interface{
	Seek(key string) uint64
	Get(key string) Record, bool, error

	NewIterator() (Iterator, error)
    NewPrefixIterator(prefix string) (Iterator, error)
    NewRangeIterator(min, max string) (Iterator, error)

	CheckBloomFilter() bool
	ValidateMerkleTree() uint64, error
}

type SSTable struct{
	Path string
	BlockManager *bm.BlockManager
	FileOffset uint64
}

func (sstable SSTable) Seek(key string) uint64 {

}

func (sstable SSTable) Get(key string) Record, bool, error {

}

func (sstable SSTable) NewIterator() Iterator, error {

}

func (sstable SSTable) NewPrefixIterator(prefix string) Iterator, error {

}

func (sstable SSTable) NewRangeIterator(min, max string) Iterator, error {

}

func (sstable SSTable) CheckBloomFilter(key string) bool {

}
func (sstable SSTable) ValidateMerkleTree(key string) uint64, error {

}

