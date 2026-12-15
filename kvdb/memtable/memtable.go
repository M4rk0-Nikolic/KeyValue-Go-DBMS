package memtable

import (
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
    "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/lsm"
)

type Memtable interface {
    Put(entry record.Record) error
    Get(key string) (record.Record, bool)
    Delete(key string, timestamp uint64) error

    NewPrefixIterator(prefix string) (lsm.Iterator, error)
    NewRangeIterator(min, max string) (lsm.Iterator, error)
    NewIterator() (lsm.Iterator, error) //used for flushing

    IsFull() bool

    IsReadOnly() bool
    SetReadOnly()
}

// Interface for the struct below

type MemtableManager struct {
    Active    Memtable
    Immutable []Memtable
    MaxTables uint64
}