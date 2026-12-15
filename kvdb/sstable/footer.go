package sstable

import (
    "encoding/binary"
    "errors"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
)

type Section struct {
    Start uint64
    End uint64
}

type Footer struct {
    DataOffset       Section
    SummaryOffset    Section
    IndexOffset      Section
    HashIndexOffset  Section
    MerkleOffset     Section
    FilterOffset     Section
    StructMeta       Section
    BlobFileID       uint64
    BlobFileSize     uint64
}

func (footer Footer)Serialize() []byte {
    buffer := []byte{}

    buffer = binary.AppendUvarint(buffer, footer.DataOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.DataOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.SummaryOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.SummaryOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.IndexOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.IndexOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.HashIndexOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.HashIndexOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.MerkleOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.MerkleOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.FilterOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.FilterOffset.End)

    return buffer
}

func ReadUvarint(data *[]byte) (uint64, error) {
    value, n := binary.Uvarint(*data)

    if n <= 0 {
        return 0, errors.New("Invalid uint64")
    }

    *data = (*data)[n:]

    return value, nil
}

func DeserializeFooter(data []byte) (Footer, error) {
    var value Footer
    var err error

    value.DataOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.DataOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.FilterOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.FilterOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.SummaryOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.SummaryOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.IndexOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.IndexOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.HashIndexOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.HashIndexOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    value.MerkleOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.MerkleOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    if len(data) != 0 {
        return value, errors.New("Unexpected trailing footer data")
    }

    return value, nil
}

func (sstable SSTableManager) readFooter() (Footer, error) {
    b, _, err := fragment.SstableRead(sstable.FileOffset, sstable.Path, sstable.BlockManager)
    if err != nil {
        return Footer{}, err
    }
    return DeserializeFooter(b)
}