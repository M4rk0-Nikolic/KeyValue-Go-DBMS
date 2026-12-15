package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/probabilistic"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
	"strconv"
	"fmt"
)

func GenerateTable(iterator lsm.Iterator, generation uint64, blockManager *bm.BlockManager) SSTableManager {
	var IndexOffsets []uint64
	var BlockHashes []Hash
	var fileOffset uint64 = 0
	var fileName string = "sstable_" + strconv.Itoa(int(generation))
	var recordCount uint64 = 0 

	var dataOffset Section = Section{}
    var filterOffset Section = Section{}
    var summaryOffset Section = Section{}
    var indexOffset Section = Section{}
    var hashIndexOffset Section = Section{}
    var MerkleOffset Section = Section{}

	// First Data Blocks
	dataOffset.Start = fileOffset
	for i, hasNext := iterator.Next(); hasNext == true; {
		valueEntry := ValueEntry {
			Timestamp: i.Timestamp,
			Tombstone: i.Tombstone,
			ValueLength: uint64(len(i.Value)),
			Value: i.Value,
		}.Serialize()

		IndexOffsets = append(IndexOffsets, fileOffset)
		
		bytesWritten, hashes, err := fragment.SstableWrite(valueEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			fmt.Println(err)
			return SSTableManager{}
		}

		fileOffset += bytesWritten
		for _, hash := range hashes {
			BlockHashes = append(BlockHashes, Hash(hash))
		}
		recordCount++
	}
	dataOffset.End = fileOffset

	// Then Index Blocks
	indexOffset.Start = fileOffset
	n := 0
	for i, hasNext := iterator.Next(); hasNext == true; {
		indexEntry := IndexEntry {
			Offset: IndexOffsets[n],
    		KeyLength: uint64(len(i.Key)),
			Key: []byte(i.Key),
		}.Serialize()
		
		bytesWritten, hashes, err := fragment.SstableWrite(indexEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			fmt.Println(err)
			return SSTableManager{}
		}

		fileOffset += bytesWritten
		for _, hash := range hashes {
			BlockHashes = append(BlockHashes, Hash(hash))
		}
		n++
	}
	indexOffset.Start = fileOffset

	// Then Sparse Index (Summary)
	summaryOffset.Start = fileOffset
	n = 0
	var indexEntry []byte
	for i, hasNext := iterator.Next(); hasNext == true; {
		if uint64(n) % SummarySparcity == 0 {
			indexEntry = IndexEntry {
				Offset: IndexOffsets[n],
				KeyLength: uint64(len(i.Key)),
				Key: []byte(i.Key),
			}.Serialize()
		}
		
		bytesWritten, hashes, err := fragment.SstableWrite(indexEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			fmt.Println(err)
			return SSTableManager{}
		}

		fileOffset += bytesWritten
		for _, hash := range hashes {
			BlockHashes = append(BlockHashes, Hash(hash))
		}
		n++
	}
	summaryOffset.Start = fileOffset
	
	// Then MetaBlock??? (Merkle Tree???) Blocks
	MerkleOffset.Start = fileOffset
	merkle := MerkleTree {
		Hashes: BuildTree(BlockHashes),
	}.Serialize()
	
	bytesWritten, _, err := fragment.SstableWrite(merkle, fileOffset, fileName, blockManager, false)
	if err != nil{
		fmt.Println(err)
		return SSTableManager{}
	}

	fileOffset += bytesWritten

	MerkleOffset.Start = fileOffset

	// Then Filter Block
	filterOffset.Start = fileOffset
	
	filter, err := probabilistic.CreateBloomFilter(uint(recordCount), 0.05)
	if err != nil{
		fmt.Println(err)
		return SSTableManager{}
	}
	filterBytes := filter.Serialize()
	
	bytesWritten, _, err = fragment.SstableWrite(filterBytes, fileOffset, fileName, blockManager, false)
	if err != nil{
		fmt.Println(err)
		return SSTableManager{}
	}

	filterOffset.Start = fileOffset

	// Finally Footer Block
	footer := Footer {
		DataOffset: dataOffset,
		FilterOffset: filterOffset, 
		SummaryOffset: summaryOffset,
		IndexOffset: indexOffset,
		HashIndexOffset: hashIndexOffset,
		MerkleOffset: MerkleOffset,
	}

	bytesWritten, _, err = fragment.SstableWrite(footer.Serialize(), fileOffset, fileName, blockManager, false)
	if err != nil{
		fmt.Println(err)
		return SSTableManager{}
	}

	return SSTableManager{
		Path: fileName,
		BlockManager: blockManager,
		FileOffset: fileOffset,
		Footer: footer,
	}
}
