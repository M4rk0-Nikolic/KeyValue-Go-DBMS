package sstable

type Section struct {
    Start uint64
    End uint64
}

type Footer struct {
    DataOffset       Section
    SummaryOffset    Section
    IndexOffset      Section
    HashIndexOffset  Section
    MetadataOffset   Section
    FilterOffset     Section
}

func (footer Footer)Serialize struct {
    buffer := []byte{}

    buffer = binary.AppendUvarint(buffer, footer.DataOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.DataOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.SummaryOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.SummaryOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.IndexOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.IndexOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.HashIndexOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.HashIndexOffset.End)

    buffer = binary.AppendUvarint(buffer, footer.MetadataOffset.Start)
    buffer = binary.AppendUvarint(buffer, footer.MetadataOffset.End)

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

    value.MetadataOffset.Start, err = ReadUvarint(&data)
    if err != nil { return value, err }
    value.MetadataOffset.End, err = ReadUvarint(&data)
    if err != nil { return value, err }

    if len(data) != 0 {
        return value, errors.New("Unexpected trailing footer data")
    }

    return value, nil
}