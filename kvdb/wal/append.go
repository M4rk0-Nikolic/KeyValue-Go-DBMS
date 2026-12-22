package wal

import (
	"errors"

	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

type Write struct {
	entry Entry
	err error
}

func (segwal *SegWAL) append(entry record.Entry) error {
	for r := range segwal.buffer {
		
	}

	return
}