package sstable

import (
    "encoding/binary"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/probabilistic"
	"strconv"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
var SummarySparcity uint64 = config.Global.SStable.SummarySparcity

func GenerateTable(iterator lsm.Iterator, generation uint64, blockManager *bm.BlockManager) SSTable {
	var IndexOffsets []uint64
	var BlockHashes []Hash
	var fileOffset uint64 = 0
	var fileName string = "sstable_" + strconv.Itoa(generation)
	var recordCount uint64 = 0 

	var dataOffset Section = Section{}
    var filterOffset Section = Section{}
    var summaryOffset Section = Section{}
    var indexOffset Section = Section{}
    var hashIndexOffset Section = Section{}
    var metadataOffset Section = Section{}

	// First Data Blocks
	dataOffset.Start = fileOffset
	for i, hasNext := iterator.Next(); hasNext == true; {
		valueEntry := ValueEntry {
			Timestamp: i.Timestamp,
			Tombstone: i.Tombstone,
			ValueLength: uint64(len(i.Value)),
			Value: i.Value
		}.Serialize()

		IndexOffsets = append(IndexOffsets, fileOffset)
		
		bytesWritten, hashes, err := SstableWrite(valueEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			return err
		}

		fileOffset += bytesWritten
		BlockHashes = append(BlockHashes, hashes)
		recordCount++
	}
	dataOffset.End = fileOffset
	i.Close()

	// Then Index Blocks
	indexOffset.Start = fileOffset
	n := 0
	for i, hasNext := iterator.Next(); hasNext == true; {
		indexEntry := IndexEntry {
			Offset: IndexOffsets[n]
    		KeyLength: uint64(len(i.Key))
			Key: i.Key
		}.Serialize()
		
		bytesWritten, hashes, err := SstableWrite(indexEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			return err
		}

		fileOffset += bytesWritten
		BlockHashes = append(BlockHashes, hashes)
		n++
	}
	indexOffset.Start = fileOffset
	i.Close()

	// Then Sparse Index (Summary)
	summaryOffset.Start = fileOffset
	n := 0
	for i, hasNext := iterator.Next(); hasNext == true; {
		if n % SummarySparcity == 0 {
			indexEntry := IndexEntry {
				Offset: IndexOffsets[n]
				KeyLength: uint64(len(i.Key))
				Key: i.Key
			}.Serialize()
		}
		
		bytesWritten, hashes, err := SstableWrite(indexEntry, fileOffset, fileName, blockManager, true)
		if err != nil{
			return err
		}

		fileOffset += bytesWritten
		BlockHashes = append(BlockHashes, hashes)
		n++
	}
	summaryOffset.Start = fileOffset
	i.Close()
	
	// Then MetaBlock??? (Merkle Tree???) Blocks
	metadataOffset.Start = fileOffset
	merkle := MerkleTree {
		Hashes: BuildTree(BlockHashes)
	}.Serialize()
	
	bytesWritten, hashes, err := SstableWrite(merkle, fileOffset, fileName, blockManager, true)
	if err != nil{
		return err
	}

	fileOffset += bytesWritten

	metadataOffset.Start = fileOffset
	i.Close()

	// Then Filter Block
	filterOffset.Start = fileOffset
	
	filter := probabilistic.CreateBloomFilter(recordCount, float64(0.05)).Serialize()
	bytesWritten, hashes, err := SstableWrite(filter, fileOffset, fileName, blockManager, true)
	if err != nil{
		return err
	}

	filterOffset.Start = fileOffset
	i.Close()

	// Finally Footer Block
	footer := Footer {
		DataOffset: dataOffset,
		FilterOffset: filterOffset, 
		SummaryOffset: summaryOffset,
		IndexOffset: indexOffset,
		HashIndexOffset: hashIndexOffset,
		MetadataOffset: metadataOffset,
	}

	bytesWritten, hashes, err := SstableWrite(footer.Serialize(), fileOffset, fileName, blockManager, true)
	if err != nil{
		return err
	}
	i.Close()

	return SSTable{
		Path: fileName,
		BlockManager: blockManager,
		FileOffset: fileOffset,
		Footer: footer
	}
}
