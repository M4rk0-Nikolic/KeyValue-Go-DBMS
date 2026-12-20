package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
	// "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/fragment"
	"errors"
	"strings"
)

type sstableIterator struct {
    sstable *SSTableManager
	end uint64
	pos uint64
	done func(key string) bool
	finished bool
	err error
}

func (it *sstableIterator) Next() (record.Entry, bool) {
	return record.Entry{}, false
}


func (it *sstableIterator) Stop() {
    it.finished = true
}

func (sstable SSTableManager)newIterator(key string, done func(key string) bool) (*sstableIterator, error) {
	// footer, err := sstable.readFooter()

	return &sstableIterator{}, nil
}

func (sstable SSTableManager) NewIterator() (*sstableIterator, error) {
	it, err := sstable.newIterator("", nil)

	if err != nil{
		return nil, err
	}
	return it, nil
}

func (sstable SSTableManager) NewPrefixIterator(prefix string) (*sstableIterator, error) {
	it, err := sstable.newIterator(prefix, func(k string) bool {
        return !strings.HasPrefix(k, prefix)
	})

	if err != nil{
		return nil, err
	}

	return it, nil
}

func (sstable SSTableManager) NewRangeIterator(min, max string) (*sstableIterator, error) {
	if max < min{
		return nil, errors.New("Min larger than max in range iterator.")
	}
	
	it, err := sstable.newIterator(min, func(key string) bool{
		return key > max
	})

	if err != nil{
		return nil, err
	}
	return it, nil
}