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