package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/config"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/probabilistic"
	"errors"
    "crypto/sha256"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var SummarySparcity uint64 = config.Global.SStable.SummarySparcity

type SSTable interface{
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
	Footer Footer
}

func (sstable SSTable) Get(key string) (Record, bool, error) {
	footerBlock := FileOffset / BlockSize
	footer, read, err := DeserializeFooter(SstableRead(footerBlock, sstable.Path, sstable.BlockManager))
	if err != nil{
		return Record{}, false, err
	}
	pointer := footer.SummaryOffset.Start

	// first two records in sparce index are the first and last keys then from there we have every xth key

	// Summary smallest and largest 
	minBytes, read, err := SstableRead(pointer, sstable.Path, sstable.BlockManager)
	if err != nil{
		return Record{}, false, err
	}
	pointer += read

	maxBytes, read, err := SstableRead(pointer, sstable.Path, sstable.BlockManager)
	if err != nil{
		return Record{}, false, err
	}
	pointer += read

	minKey := DeserializeIndexEntry(minBytes).Key
    maxKey := DeserializeIndexEntry(maxBytes).Key

	if (key < minKey) || (key > maxKey) {
        return Record{}, false, nil
    }

	// Summary block
	indexPointer := footer.IndexOffset.Start
    for pointer < footer.SummaryOffset.End {
        entryBytes, read, err := SstableRead(pointer, sstable.Path, sstable.BlockManager)
        if err != nil {
            return Record{}, false, err
        }
        pointer += read

        entry := DeserializeIndexEntry(entryBytes)
        if entry.Key > key {
            break
        }
        indexPointer = entry.Offset // offset INTO THE INDEX section
        if entry.Key == key {
            break
        }
    }

	// Index block
	var dataOffset uint64
    found := false
    for i := uint64(0); i < SummarySparcity && indexPointer < footer.IndexOffset.End; i++ {
        entryBytes, read, err := SstableRead(indexPointer, sstable.Path, sstable.BlockManager)
        if err != nil {
            return Record{}, false, err
        }
        indexPointer += read

        entry := DeserializeIndexEntry(entryBytes)
        if entry.Key == key {
            dataOffset = entry.Offset
            found = true
            break
        }
        if entry.Key > key {
            break
        }
    }
    if !found {
        return Record{}, false, nil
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

func (sstable SSTable) CheckBloomFilter(key string) (bool, error) {
	footerBlock := FileOffset / BlockSize
	footer, read, err := DeserializeFooter(SstableRead(footerBlock, sstable.Path, sstable.BlockManager))
	if err != nil{
		return false, err
	}

    bf := probabilistic.DeserializeBloomFilter(SstableRead(footer.FilterOffset.Start, sstable.Path, sstable.BlockManager))

    if isPresent := bf.Query([]byte(key)); !isPresent {
        return false, nil
    }

    return true, nil
}

func (sstable SSTable) ValidateMerkleTree(key string) (int, error) {
    footerBlock := FileOffset / BlockSize
	footer, read, err := DeserializeFooter(SstableRead(footerBlock, sstable.Path, sstable.BlockManager))
	if err != nil{
		return Record{}, false, err
	}

    hashes := []Hash
    start := footer.summaryOffset.Start
    end := footer.metadataOffset.Start

    for start != end{
        ([]byte, uint64, error)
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

