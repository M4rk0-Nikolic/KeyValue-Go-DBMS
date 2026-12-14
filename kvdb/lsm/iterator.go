package lsm

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"

type Iterator interface {
	Next() (record.Record, bool)
	Stop()
}

type lsmIterator struct {

}

func (it *lsmIterator) Next() (record.Record, bool) {
	return record.Record{}, false
}

func (it *lsmIterator) Stop() {
	return
}