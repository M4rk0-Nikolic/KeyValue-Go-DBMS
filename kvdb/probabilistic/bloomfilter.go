package probabilistic

import (
	"encoding/binary"
	"math"
	"errors"
	"github.com/twmb/murmur3"
	"math/rand"
	"unsafe"
)

// https://pkg.go.dev/github.com/twmb/murmur3

type BloomFilter struct {
	M uint
	K uint
	P float64
	Length uint
	HashSeeds []HashSeed // murmur32 is assumed for all seeds
	Array []uint64 // Bit packing all the uint64s for least amount of memory usage
}

type HashSeed struct {
	Seed [4]byte
}

func (h HashSeed) Hash(data []byte) uint32 {
	return murmur3.SeedSum32(binary.LittleEndian.Uint32(h.Seed[:]), data)
}

func CalculateM(expectedElements uint, falsePositiveRate float64) uint {
	return uint(math.Ceil(float64(expectedElements) * float64(math.Log(falsePositiveRate)) / math.Pow(math.Log(2), float64(2))))
}

func CalculateK(expectedElements uint, m uint) uint {
	return uint(math.Ceil((float64(m) / float64(expectedElements)) * math.Log(2)))
}

func CreateHashFunctions(k uint) []HashSeed{
	var h []HashSeed = make([]HashSeed, int(k))

	for i := range h {
		seed := [4]byte{}
		binary.LittleEndian.PutUint32(seed[:], rand.Uint32()) // Storing hash seed in bytes for easy serialization
		h[i] = HashSeed{ Seed : seed }
	}

	return h
}

func CreateBloomFilter(expectedElements uint, falsePositiveRate float64) (*BloomFilter, error){
	if !(0.0 < falsePositiveRate && falsePositiveRate < 1.0){
		return &BloomFilter{}, errors.New("Error Rate has to be between (0,1).")
	}

	m := CalculateM(expectedElements, falsePositiveRate)
	k := CalculateK(expectedElements, m)

	var hashes []HashSeed = CreateHashFunctions(k)

	return &BloomFilter{
		M:m,
		K:k,
		P:falsePositiveRate,
		Length: expectedElements,
		HashSeeds: hashes,
		Array: make([]uint64, (expectedElements+63)>>6),
	}, nil
}

func (bf *BloomFilter)Add(element []byte) {
	for _, i := range bf.HashSeeds {
		offset := i.Hash(element) % uint32(bf.Length)
		ChangeNthBitTo(&bf.Array, offset,  1)
	}
}

func (bf BloomFilter)Query(element []byte) bool{
	present := 0
	for _, i := range bf.HashSeeds {
		offset := i.Hash(element) % uint32(bf.Length)
		if IsNthBitOne(&bf.Array, offset) {
			present += 1
		}
	}

	if present == len(bf.HashSeeds){
		return true
	}
	
	return false
}

func (bf BloomFilter)Serialize() []byte{
	serial := make([]byte, len(bf.Array)*8 + len(bf.HashSeeds)*4 + 2*8) // adding 2*8 for two fields at the beginning, length of array and length of hashes (in bytes)
	offset := 0
	
	binary.LittleEndian.PutUint64(serial[offset:offset+8], uint64(len(bf.Array)))
	offset += 8
	binary.LittleEndian.PutUint64(serial[offset:offset+8], uint64(len(bf.HashSeeds)))
	offset += 8

	//binary.LittleEndian.PutUint64(serial, uint64(len(bf.HashSeeds)))
	//binary.LittleEndian.PutUint64(serial, uint64(len(bf.HashSeeds))) // need to loop over and over with offset for the writer below is optimization
	
	arrayBytes := unsafe.Slice((*byte)(unsafe.Pointer(&bf.Array[0])), len(bf.Array)*8)
	copy(serial[offset:], arrayBytes)
	offset += len(arrayBytes)
	seedBytes := unsafe.Slice((*byte)(unsafe.Pointer(&bf.HashSeeds[0])), len(bf.HashSeeds)*4)
	copy(serial[offset:], seedBytes)

	return serial
}

func DeserializeBloomFilter(array []byte) *BloomFilter{
	offset := 0

	bf := BloomFilter{}
	
	lenarray := binary.LittleEndian.Uint64(array[offset:offset+8])
	offset += 8
	lenhashes := binary.LittleEndian.Uint64(array[offset:offset+8])
	offset += 8

	bf.Array = make([]uint64, lenarray)
	bf.HashSeeds = make([]HashSeed, lenhashes)

	// bfArrayBytes := unsafe.Slice((*byte)(unsafe.Pointer(&bf.Array[0])), lenarray*8)
	// copy(bfArrayBytes, array[offset : offset+int(lenarray*8)])
	// offset += int(lenarray * 8)

	for i := range bf.Array {
		bf.Array[i] = binary.LittleEndian.Uint64(array[offset : offset+8])
		offset += 8
	}

	// bfSeedBytes := unsafe.Slice((*byte)(unsafe.Pointer(&bf.HashSeeds[0])), lenhashes*4)
	// copy(bfSeedBytes, array[offset : offset+int(lenhashes*4)])

	for i := range bf.HashSeeds {
		copy(bf.HashSeeds[i].Seed[:], array[offset:offset+4])
		offset += 4
	}

	bf.Length = uint(lenarray)

	return &bf
}