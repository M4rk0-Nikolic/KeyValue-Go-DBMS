package sstable

import (
	// "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
    // "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/probabilistic"
    // "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
	// "errors"
    // "crypto/sha256"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var SummarySparcity uint64 = config.Global.SStable.SummarySparcity

type SSTable interface{
    Seek(key string) (uint64, uint64, bool, bool, error)
	// Get(key string) (record.Record, bool, error)

	NewIterator() (*sstableIterator, error)
    NewPrefixIterator(prefix string) (*sstableIterator, error)
    NewRangeIterator(min, max string) (*sstableIterator, error)

	CheckBloomFilter() bool
	ValidateMerkleTree() (uint64, error)
}

type SSTableManager struct{
	Path string
	BlockManager *bm.BlockManager
	FileOffset uint64
	Footer Footer
}


// func (sstable SSTableManager) CheckBloomFilter(key string) (bool, error) {
// 	footer, err := sstable.readFooter()
// 	if err != nil{ return false, err }

//     filterBytes, _, err := fragment.SstableRead(footer.FilterOffset.Start, sstable.Path, sstable.BlockManager)
//     if err != nil {
//         return false, err
//     }

//     bf := probabilistic.DeserializeBloomFilter(filterBytes)

//     if isPresent := bf.Query([]byte(key)); !isPresent {
//         return false, nil
//     }

//     return true, nil
// }

// func (sstable SSTableManager) ValidateMerkleTree(key string) ([]int, error) {
//     footer, err := sstable.readFooter()
// 	if err != nil{ return nil, err }

//     var hashes []Hash
//     start := footer.DataOffset.Start
//     end := footer.DataOffset.End

//     for start != end{
//         currentBlock, bytesRead, err := fragment.SstableRead(start, sstable.Path, sstable.BlockManager)
//         if err != nil{
//             return nil, err
//         }

//         hashes = append(hashes, Hash(sha256.Sum256(currentBlock)))
//         start += bytesRead
//     }

//     merkleBytes, _, err := fragment.SstableRead(start, sstable.Path, sstable.BlockManager)
//     if err != nil{
//         return nil, err
//     }

//     treeRead, err := DeserializeMerkleTree(merkleBytes)
//     if err != nil{
//         return nil, err
//     }

//     treeTrusted := MerkleTree{
//         Hashes: BuildTree(hashes),
//     }

//     return CheckMerkleDifferences(&treeTrusted, treeRead), nil
// }