package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/probabilistic"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
	"errors"
    "crypto/sha256"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var SummarySparcity uint64 = config.Global.SStable.SummarySparcity

type SSTable interface{
    Seek(key string) (uint64, uint64, bool, bool, error)
	Get(key string) (record.Record, bool, error)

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

// Note that the returned values here may not correspond to the same data entry and index entry
// - first uint64 is for the data entry of the exact matching string key (for the Get() function of the sstable)
// - second uint64 is for the first index entry >= to the key with the key as its prefix (for the iterators)
func (sstable SSTableManager) Seek(key string) (uint64, uint64, bool, bool, error) {
	footer, err := sstable.readFooter()
	if err != nil{ return 0, 0, false, false, err }
	pointer := footer.SummaryOffset.Start

	// First two records in sparse index are the first and last keys then from there we have every xth key
	// Summary smallest and largest 
	b, read, err := fragment.SstableRead(pointer, sstable.Path, sstable.BlockManager)
    if err != nil { return 0, 0, false, false, err }
    pointer += read
    _, err = DeserializeIndexEntry(b)
    if err != nil { return 0, 0, false, false, err }

    b, read, err = fragment.SstableRead(pointer, sstable.Path, sstable.BlockManager)
    if err != nil { return 0, 0, false, false, err }
    pointer += read
    maxKey, err := DeserializeIndexEntry(b)
    if err != nil { return 0, 0, false, false, err }

	if (key > string(maxKey.Key)) {
        return 0, 0, false, false, nil
    }

	// Summary block
	indexPointer := footer.IndexOffset.Start
    for pointer < footer.SummaryOffset.End {
        entryBytes, read, err := fragment.SstableRead(pointer, sstable.Path, sstable.BlockManager)
        if err != nil { return 0, 0, false, false, err }
        pointer += read

        entry, err := DeserializeIndexEntry(entryBytes)
        if err != nil { return 0, 0, false, false, err }
        if string(entry.Key) > key {
            break
        }
        indexPointer = entry.Offset // offset INTO THE INDEX section
    }

	// Index block
    for indexPointer < footer.IndexOffset.End {
        entryStart := indexPointer // where this index entry begins
        
        entryBytes, read, err := fragment.SstableRead(indexPointer, sstable.Path, sstable.BlockManager)
        if err != nil { return 0, 0, false, false, err }
        indexPointer += read

        entry, err := DeserializeIndexEntry(entryBytes)
        if err != nil { return 0, 0, false, false, err }
        x := string(entry.Key)

        if x < key {
            continue
        }

        return entry.Offset, entryStart, x == key, true, nil
    }
    return 0, 0, false, false, errors.New("Somethign went wrong with sstable seek")
}

func (sstable SSTableManager) Get(key string) (record.Record, bool, error) {
	dataOffset, _, found, _, err := sstable.Seek(key)

    if err != nil {
        return record.Record{}, false, err
    }

    if !found {
        return record.Record{}, false, nil
    }

    // Data block
	valueBytes, _, err := fragment.SstableRead(dataOffset, sstable.Path, sstable.BlockManager)
    if err != nil {
        return record.Record{}, false, err
    }
    ve, err := DeserializeValueEntry(valueBytes)
    if err != nil {
        return record.Record{}, false, err
    }

    return record.Record{
        Key:       key,
        Value:     ve.Value,
        Tombstone: ve.Tombstone,
        Timestamp: ve.Timestamp,
    }, true, nil
}

func (sstable SSTableManager) CheckBloomFilter(key string) (bool, error) {
	footer, err := sstable.readFooter()
	if err != nil{ return false, err }

    filterBytes, _, err := fragment.SstableRead(footer.FilterOffset.Start, sstable.Path, sstable.BlockManager)
    if err != nil {
        return false, err
    }

    bf := probabilistic.DeserializeBloomFilter(filterBytes)

    if isPresent := bf.Query([]byte(key)); !isPresent {
        return false, nil
    }

    return true, nil
}

func (sstable SSTableManager) ValidateMerkleTree(key string) ([]int, error) {
    footer, err := sstable.readFooter()
	if err != nil{ return nil, err }

    var hashes []Hash
    start := footer.DataOffset.Start
    end := footer.DataOffset.End

    for start != end{
        currentBlock, bytesRead, err := fragment.SstableRead(start, sstable.Path, sstable.BlockManager)
        if err != nil{
            return nil, err
        }

        hashes = append(hashes, Hash(sha256.Sum256(currentBlock)))
        start += bytesRead
    }

    merkleBytes, _, err := fragment.SstableRead(start, sstable.Path, sstable.BlockManager)
    if err != nil{
        return nil, err
    }

    treeRead, err := DeserializeMerkleTree(merkleBytes)
    if err != nil{
        return nil, err
    }

    treeTrusted := MerkleTree{
        Hashes: BuildTree(hashes),
    }

    return CheckMerkleDifferences(&treeTrusted, treeRead), nil
}

