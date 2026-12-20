package sstable

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"

const (
	FormatVersion uint32 = 1

	FooterMagic uint64 = 0x42415453535F564B // KV_SSTAB

	FooterSize = 64
	BlockHandleSlotSize = 20

	FooterBlockIndexOffset = 0
	FooterMetaIndexOffset = FooterBlockIndexOffset + BlockHandleSlotSize
	FooterVersionOffset = FooterMetaIndexOffset + BlockHandleSlotSize
	FooterFlagsOffset = FooterVersionOffset + 4
	FooterReservedOffset = FooterFlagsOffset + 4
	FooterMagicOffset = FooterSize - 8

	BlockTrailerSize = 5
	CompressionTypeSize = 1
	
	BucketNumberSize = 2
	RestartOffsetSize = 4
	RestartCountSize = 4

	DefaultRestartInterval = 16

	MaxRestartIndex uint8 = 253
	HashIndexCollision uint8 = 254
	HashIndexNoEntry uint8 = 255
	MaxHashIndexRestarts = 253
	MaxHashIndexBuckets = 65535
	DefaultHashIndexLoadFactor = 0.75
	MinHashIndexLoadFactor  = 0.5
	MaxHashIndexLoadFactor = 1.0

	DefaultBloomFalsePositiveRate = 0.01
)

// Data block ending
// ... data entries ...
// [restart offsets]     num_restarts × uint32
// [num_restarts]        uint32
// [hash buckets]        num_buckets × uint8        // present if num_buckets > 0
// [num_buckets]         uint16                     // 0 if hash index omitted
// [trailer]             compression (1B) + CRC32C (4B)
// [physical padding]    to BlockManager block boundary
// Block index ending
// ... BlockIndexEntry records ...
// [restart offsets]     num_restarts × uint32
// [num_restarts]        uint32
// [num_buckets = 0]     uint16                     // always 0, no buckets
// [trailer]             compression (1B) + CRC32C (4B)
// [physical padding]    to BlockManager block boundary

// Data/index block payload:
//
//	entries...
//	restart offsets [num_restarts]uint32
//	num_restarts uint32
//	hash buckets [num_buckets]uint8   (data blocks; index blocks use 0)
//	num_buckets uint16
//
// Entry:
//
//	shared uvarint | unshared uvarint | value_len uvarint
//	user_key_suffix [unshared]byte
//	timestamp uvarint | sequence uvarint | type uvarint
//	value [value_len]byte
//
// shared is the number of bytes shared with the previous user key. Every
// RestartInterval-th entry (and the first entry) uses shared=0 and stores the
// full user key. Numeric key fields are uvarint-encoded in the SSTable even
// though record.InternalKey keeps them as fixed-width Go fields.
//
// Meta-index payload:
//
//	count uvarint
//	repeated: name_len uvarint | name | offset uvarint | size uvarint

type CompressionType uint8

const (
	CompressionNone CompressionType = iota
)

// BlockHandle points to a logical block. Offset and Size are encoded as uvarint64 when serialized.
type BlockHandle struct {
	Offset uint64
	Size uint64
}

type BlockTrailer struct {
	Compression CompressionType
	CRC32      uint32
}

//type Footer struct {
//	BlockIndex BlockHandle
//	MetaIndex BlockHandle
//}

// BlockIndexEntry is one entry in the block index block.
// Key is the last internal key of the data block (upper bound). A lookup
// selects the first index entry whose Key >= target. Separator shortening can
// replace Key with a shorter separator later.
type BlockIndexEntry struct {
	Key    record.InternalKey
	Handle BlockHandle
}

const (
	MetaFilter = "filter"
	MetaMerkle = "merkle"
	MetaProperties = "properties"
	MetaRangeDeletions = "range_deletions"
	MetaStructMeta = "struct_meta"
)

type MetaIndexEntry struct {
	Name   string
	Handle BlockHandle
}

// DataBlockHashIndex is stored at the end of a data block payload.
// Buckets: 0..253 restart interval, 254 collision, 255 empty.
// Bucket index = murmur3.Sum32(userKey) % len(Buckets).
type DataBlockHashIndex struct {
	Buckets []byte
}

type TableOptions struct {
	BlockSize uint64 // target uncompressed block payload size
	RestartInterval int
	HashIndexEnabled  bool
	HashIndexLoadFactor float64
	BloomFalsePositiveRate float64
	Compression CompressionType
}

type TableProperties struct {
	EntryCount     uint64
	DataBlockCount uint64
	MinUserKey     []byte
	MaxUserKey     []byte
	MinTimestamp   uint64
	MaxTimestamp   uint64
}