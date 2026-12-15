package fragment

import (
	"hash/crc32"
	"errors"
	"encoding/binary"
	"crypto/sha256"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024

func ReadSingleFragment(data []byte) (Fragment, bool, error){
	for !(len(data) < Total) {
		fragmentHeader := data[:Total]
		expectedCrc32 := binary.LittleEndian.Uint32(fragmentHeader)
		size := binary.LittleEndian.Uint16(fragmentHeader[4:])
		typ := FragmentType(fragmentHeader[6])

		if expectedCrc32 != crc32.ChecksumIEEE(data[Total:Total+int(size)]){
			return Fragment{}, false, errors.New("Corupted fragment detected.")
		}

		var isFinished bool = (typ == Full) || (typ == End)

		return Fragment{
			CRC: expectedCrc32,
			Size: size,
			Type: typ,
			Payload: data[Total:Total+int(size)],
		}, isFinished, nil
	}
	return Fragment{}, false, errors.New("Insufficient data for fragment header.")
}

func CreateFragmentedPayload(data []byte, remaining uint64) ([]byte, error) { 
	output := make([]byte, 0)

	var first bool = true
	
	for len(data) > 0 {
		if remaining < uint64(Total) {
			output = append(output, make([]byte, remaining)...)
			remaining = BlockSize
			continue
		}

		n := min(uint64(len(data)), remaining - Total)
		last := n == uint64(len(data))

		var typ FragmentType
		switch {
		case first && last:
			typ = Full
		case first:
			typ = Start
		case last:
			typ = End
		case !first && !last:
			typ = Middle
		}

		payload := data[:n]

		output = append(output, Fragment{ 
			Type: typ,
			Payload: payload,
			CRC: crc32.ChecksumIEEE(payload),
			Size: uint16(len(payload)),
		}.SerializeFragment()...)

		data = data[n:]
		first = false
	}

	return output, nil
}

func SstableWrite(payload []byte, fileOffset uint64, fileName string, blockManager *bm.BlockManager, getHashes bool) (uint64, [][32]byte, error){
	var hashes [][32]byte

	block := fileOffset / BlockSize
	remaining := fileOffset % BlockSize

	data, err := CreateFragmentedPayload(payload, remaining)	
	if err != nil{
		return 0, [][32]byte{}, err
	}

	currentBlock := make([]byte, BlockSize)
	currentBlock, err2 := blockManager.ReadBlock(fileName, block)

	if err2 != nil {
		return 0, [][32]byte{}, err2
	}

	for len(data) > 0 {
		if remaining == 0 {
			if getHashes{
				hashes = append(hashes, sha256.Sum256(currentBlock))
			}

			remaining = BlockSize
			currentBlock = make([]byte, BlockSize)
			continue
		}

		block = fileOffset / BlockSize

		amountOfBytes := min(BlockSize, uint64(len(data)))

		copy(currentBlock[BlockSize-remaining:], data[:amountOfBytes])

		blockManager.WriteBlock(fileName, block, currentBlock)

		data = data[amountOfBytes:]
		remaining -= amountOfBytes
		fileOffset += amountOfBytes
	}

	return uint64(len(data)), hashes, nil
}

func SstableRead(fileOffset uint64, fileName string, blockManager *bm.BlockManager) ([]byte, uint64, error){
	var fullEntry []byte
	offset := fileOffset

	for {
		blockNumber := offset / BlockSize
		remaining := offset % BlockSize

		block, err := blockManager.ReadBlock(fileName, blockNumber)
		if err != nil {
			return nil, 0, err
		}

		fragment, isLast, err2 := ReadSingleFragment(block[remaining:])
		if err2 != nil {
			return nil, 0, err2
		}

		fullEntry = append(fullEntry, fragment.Payload...)
		offset += uint64(len(fragment.Payload)) + Total

		if isLast {
			break
		}
	}

	return fullEntry, offset - fileOffset, nil
}