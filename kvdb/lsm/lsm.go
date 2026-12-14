package lsm

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
)

type LSMTree interface {

	PrefixScan(prefix string, pageNumber, pageSize uint64) ([]record.Record, error)
	RangeScan(min, max string, pageNumber, pageSize uint64) ([]record.Record, error)
	PrefixIterator(prefix string) (Iterator, error)
	RangeIterator(min, max string) (Iterator, error)

}