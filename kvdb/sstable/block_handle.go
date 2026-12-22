package sstable

import (
	"errors"
	"encoding/binary"
)

var ErrInvalidBlockHandle error = errors.New("sstable: invalid block handle")

func (h BlockHandle) AppendTo(dst []byte) []byte {
	dst = binary.AppendUvarint(dst, h.Offset)
	dst = binary.AppendUvarint(dst, h.Size)
	return dst
}

func (h BlockHandle) Encode() []byte {
	return h.AppendTo(nil)
}

func DecodeBlockHandle(data []byte) (BlockHandle, int, error) {
	if len(data) == 0 {
		return BlockHandle{}, 0, ErrInvalidBlockHandle
	}

	offset, n := binary.Uvarint(data)
	if n <= 0 {
		return BlockHandle{}, 0, ErrInvalidBlockHandle
	}

	size, m := binary.Uvarint(data[n:])
	if m <= 0 {
		return BlockHandle{}, 0, ErrInvalidBlockHandle
	}

	return BlockHandle{Offset: offset, Size: size}, n + m, nil
}