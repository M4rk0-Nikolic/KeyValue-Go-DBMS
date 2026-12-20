package sstable

import (
    "encoding/binary"
    "errors"
    // "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
)

func ReadUvarint(data *[]byte) (uint64, error) {
    value, n := binary.Uvarint(*data)

    if n <= 0 {
        return 0, errors.New("Invalid uint64")
    }

    *data = (*data)[n:]

    return value, nil
}

func (sstable SSTableManager) readFooter() (Footer, error) {
    return Footer{}, nil
}