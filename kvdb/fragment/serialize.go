package fragment

import (
    "encoding/binary"
    "errors"
)

func (fragment Fragment) SerializeFragment() []byte{
	result := make([]byte, fragment.Size + SizeSize + CrcSize + TypeSize)
	
	binary.LittleEndian.PutUint32(result, fragment.CRC)
	binary.LittleEndian.PutUint16(result[CrcSize:], fragment.Size)
	
	result[CrcSize+SizeSize] = byte(fragment.Type)

	copy(result[SizeSize + CrcSize + TypeSize:], fragment.Payload)

	return result
}

func DeserializeFragment(data []byte) (Fragment, int, error) {
    var fragment Fragment
    offset := 0

    headerSize := CrcSize + SizeSize + TypeSize

    if len(data) < headerSize {
        return fragment, 0, errors.New("Incomplete fragment header")
    }

    fragment.CRC = binary.LittleEndian.Uint32(data[offset:])
    offset += CrcSize

    fragment.Size = binary.LittleEndian.Uint16(data[offset:])
    offset += SizeSize

    fragment.Type = FragmentType(data[offset])
    offset += TypeSize

    if int(fragment.Size) > len(data) - offset {
        return fragment, 0, errors.New("Incomplete fragment payload")
    }

    fragment.Payload = make([]byte, int(fragment.Size))

	copy(fragment.Payload, data[offset:offset+int(fragment.Size)])
    offset += int(fragment.Size)

    return fragment, offset, nil
}