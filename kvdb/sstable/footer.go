package sstable

import (
	"encoding/binary"
	"errors"
)

var (
	ErrInvalidFooterSize        = errors.New("sstable: invalid footer size")
	ErrBadFooterMagic           = errors.New("sstable: bad footer magic")
	ErrUnsupportedFormatVersion = errors.New("sstable: unsupported format version")
	ErrCorruptedFooter          = errors.New("sstable: corrupted footer")
)

func (f Footer) Serialize() []byte {
	buf := make([]byte, FooterSize)

	blockIndex := f.BlockIndex.Encode()
	copy(buf[FooterBlockIndexOffset:FooterBlockIndexOffset+BlockHandleSlotSize], blockIndex)

	metaIndex := f.MetaIndex.Encode()
	copy(buf[FooterMetaIndexOffset:FooterMetaIndexOffset+BlockHandleSlotSize], metaIndex)

	binary.LittleEndian.PutUint32(buf[FooterVersionOffset:], FormatVersion)
	binary.LittleEndian.PutUint64(buf[FooterMagicOffset:], FooterMagic)

	return buf
}

func decodeBlockHandleSlot(slot []byte) (BlockHandle, error) {
	handle, n, err := DecodeBlockHandle(slot)
	if err != nil {
		return BlockHandle{}, err
	}
	for _, b := range slot[n:] {
		if b != 0 {
			return BlockHandle{}, ErrInvalidBlockHandle
		}
	}
	return handle, nil
}

func DecodeFooter(buf []byte) (Footer, error) {
	if len(buf) != FooterSize {
		return Footer{}, ErrInvalidFooterSize
	}

	if binary.LittleEndian.Uint64(buf[FooterMagicOffset:FooterMagicOffset+8]) != FooterMagic {
		return Footer{}, ErrBadFooterMagic
	}

	version := binary.LittleEndian.Uint32(buf[FooterVersionOffset : FooterVersionOffset+4])
	if version != FormatVersion {
		return Footer{}, ErrUnsupportedFormatVersion
	}

	for _, b := range buf[FooterReservedOffset:FooterMagicOffset] {
		if b != 0 {
			return Footer{}, ErrCorruptedFooter
		}
	}

	blockIndex, err := decodeBlockHandleSlot(buf[FooterBlockIndexOffset : FooterBlockIndexOffset+BlockHandleSlotSize])
	if err != nil {
		return Footer{}, err
	}

	metaIndex, err := decodeBlockHandleSlot(buf[FooterMetaIndexOffset : FooterMetaIndexOffset+BlockHandleSlotSize])
	if err != nil {
		return Footer{}, err
	}

	return Footer{
		BlockIndex: blockIndex,
		MetaIndex:  metaIndex,
	}, nil
}

func ReadUvarint(data *[]byte) (uint64, error) {
    value, n := binary.Uvarint(*data)

    if n <= 0 {
        return 0, ErrInvalidUvarInt
    }

    *data = (*data)[n:]

    return value, nil
}

func (sstable SSTableManager) readFooter() (Footer, error) {
    return Footer{}, nil
}