package lsm

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"

type Iterator interface {
	Next() (record.Entry, bool)
	Stop()
}

type lsmIterator struct {
}

func (it *lsmIterator) Next() (record.Entry, bool) {
	return record.Entry{}, false
}

func (it *lsmIterator) Stop() {
	return
}
