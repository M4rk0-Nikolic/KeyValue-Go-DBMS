package sstable

import (
    "encoding/binary"
)

type BlobIndex struct {
    FileID      uint64
    Offset      uint64
    Size        uint64
    CRC32       uint32
    Compression uint8
}

func (b BlobIndex) Serialize() []byte {
    buf := binary.AppendUvarint(nil, b.FileID)

    buf = binary.AppendUvarint(buf, b.Offset)

    buf = binary.AppendUvarint(buf, b.Size)
    
    return append(buf, b.Compression)
}

