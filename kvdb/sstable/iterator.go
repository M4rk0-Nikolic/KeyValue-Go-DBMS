package sstable

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"

type sstableIterator struct {
    StartPointer uint64
	StartPointer uint64
}

func (it *sstableIterator) Next() (record.Record, bool) {
	
}

func (it *sstableIterator) Stop() {
    
}

func (sstable SSTable) NewIterator() (lsm.Iterator, error) {
	return lsm.Iterator{}
}

func (sstable SSTable) NewPrefixIterator(prefix string) (lsm.Iterator, error) {

}

func (sstable SSTable) NewRangeIterator(min, max string) (lsm.Iterator, error) {

}