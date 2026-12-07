package memtable

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"

type Memtable interface {
    Put(entry Record) error
    Get(key string) (Record, bool)
    Delete(key string, timestamp uint64) error

    NewPrefixIterator(prefix string) (Iterator, error)
    NewRangeIterator(min, max string) (Iterator, error)
    NewIterator() (Iterator, error) //used for flushing

    IsFull() bool

    IsReadOnly() bool
    SetReadOnly()
}

type MemtableManager struct {
    Active    Memtable
    Immutable []Memtable
    MaxTables uint64
}