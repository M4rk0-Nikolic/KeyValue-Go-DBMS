package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/probabilistic"
	"errors"
    "crypto/sha256"
    "strings"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var SummarySparcity uint64 = config.Global.SStable.SummarySparcity

type SSTable interface{
    Seek(key string) uint64, uint64, bool, bool, error
	Get(key string) Record, bool, error

	NewIterator() (*sstableIterator, error)
    NewPrefixIterator(prefix string) (*sstableIterator, error)
    NewRangeIterator(min, max string) (*sstableIterator, error)

	CheckBloomFilter() bool
	ValidateMerkleTree() uint64, error
}

type SSTableManager struct{
	Path string
	BlockManager *bm.BlockManager
	FileOffset uint64
	Footer Footer
}

func (sstable SSTableManager) readFooter() (Footer, error) {
    b, _, err := SstableRead(s.FileOffset, s.Path, s.BlockManager)
    if err != nil {
        return Footer{}, err
    }
    return DeserializeFooter(b)
}

// Note that the returned values here may not correspond to the same data entry and index entry
// - first uint64 is for the data entry of the exact matching string key (for the Get() function of the sstable)
// - second uint64 is for the first index entry >= to the key with the key as its prefix (for the iterators)
func (sstable SSTableManager) Seek(key string) (uint64, uint64, bool, bool, error) {
	footer, err := sstable.readFooter()
	if err != nil{ return 0, 0, false, err }
	pointer := footer.SummaryOffset.Start

	// First two records in sparse index are the first and last keys then from there we have every xth key
	// Summary smallest and largest 
	b, read, err := SstableRead(pointer, s.Path, s.BlockManager)
    if err != nil { return 0, 0, false, false, err }
    pointer += read
    minKey, err := DeserializeIndexEntry(b)
    if err != nil { return 0, 0, false, false, err }

    b, read, err = SstableRead(pointer, s.Path, s.BlockManager)
    if err != nil { return 0, 0, false, false, err }
    pointer += read
    maxKey, err := DeserializeIndexEntry(b)
    if err != nil { return 0, 0, false, false, err }

	if (key > maxKey) {
        return 0, 0, false, false, nil
    }

	// Summary block
	indexPointer := footer.IndexOffset.Start
    for pointer < footer.SummaryOffset.End {
        entryBytes, read, err := SstableRead(pointer, sstable.Path, sstable.BlockManager)
        if err != nil { return 0, 0, false, false, err }
        pointer += read

        entry, err := DeserializeIndexEntry(entryBytes)
        if err != nil { return 0, 0, false, false, err }
        if entry.Key > key {
            break
        }
        indexPointer = entry.Offset // offset INTO THE INDEX section
    }

	// Index block
	var dataOffset uint64
    var indexOffset uint64
    var foundExact bool
    var foundLargerEqual bool
    for indexPointer < footer.IndexOffset.End {
        entryBytes, read, err := SstableRead(indexPointer, sstable.Path, sstable.BlockManager)
        if err != nil { return 0, 0, false, false, err }
        indexOffset = indexPointer

        entry, err := DeserializeIndexEntry(entryBytes)
        if err != nil { return 0, 0, false, false, err }
        x := string(entry.Key)

        if x < key {
            indexPointer += read
            continue
        }

        if (x == key){
            dataOffset = entry.Offset
            indexOffset = indexPointer
            foundExact = true
            foundLargerEqual = true
            break
        }

        dataOffset = 0
        indexOffset = 0
        foundExact = false
        foundLargerEqual = false
        break
    }

    return dataOffset, indexOffset, foundExact, foundLargerEqual, nil
}

func (sstable SSTableManager) Get(key string) (record.Record, bool, error) {
	dataOffset, _, found, __, err := sstable.Seek(key)

    if err != nil {
        return record.Record{}, false, err
    }

    if !found {
        return record.Record{}, false, nil
    }

    // Data block
	valueBytes, _, err := SstableRead(dataOffset, sstable.Path, sstable.BlockManager)
    if err != nil {
        return Record{}, false, err
    }
    ve := DeserializeValueEntry(valueBytes)

    return Record{
        Key:       key,
        Value:     ve.Value,
        Tombstone: ve.Tombstone,
        Timestamp: ve.Timestamp,
    }, true, nil
}

func (sstable SSTableManager) CheckBloomFilter(key string) (bool, error) {
	footer, err := sstable.readFooter()
	if err != nil{ return false, err }

    bf := probabilistic.DeserializeBloomFilter(SstableRead(footer.FilterOffset.Start, sstable.Path, sstable.BlockManager))

    if isPresent := bf.Query([]byte(key)); !isPresent {
        return false, nil
    }

    return true, nil
}

func (sstable SSTableManager) ValidateMerkleTree(key string) (int, error) {
    footer, err := sstable.readFooter()
	if err != nil{ return record.Record{}, false, err }

    hashes := []Hash
    start := footer.summaryOffset.Start
    end := footer.metadataOffset.Start

    for start != end{
        currentBlock, bytesRead, err := SstableRead(start, sstable.Path, sstable.BlockManager)
        if err != nil{
            return nil, err
        }

        hashes = append(hashes, Hash{sha256.Sum256(currentBlock)})
        start += bytesRead
    }

    merkleBytes, bytesRead, err := SstableRead(start, sstable.Path, sstable.BlockManager)
    treeRead, err := DeserializeMerkleTree(merkleBytes)

    if err != nil{
        return nil, err
    }

    treeTrusted := MerkleTree{
        Hashes: MerkleBuildTree(hashes)
    }

    return CheckMerkleDifferences(&treeTrusted, &treeRead)
}

