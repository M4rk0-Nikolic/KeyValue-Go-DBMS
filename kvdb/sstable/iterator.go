package sstable

import (
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"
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

func (it *sstableIterator) Next() (record.Record, bool) {
	if it.finished == true {
		return record.Record{}, false
	}
	
	for it.pos < it.end {
		b, read, err := fragment.SstableRead(it.pos, it.sstable.Path, it.sstable.BlockManager)
		if err != nil {
			it.err, it.finished = err, true
			return record.Record{}, false
		}
		it.pos += read

		index, err := DeserializeIndexEntry(b)
		if err != nil {
			it.err, it.err, it.finished = err, true
			return record.Record{}, false
		}
		key := string(index.Key)

		if it.done != nil && it.done(key) {
			it.finished = true
            return record.Record{}, false
		}

		vb, _, err := fragment.SstableRead(index.Offset, it.sstable.Path, it.sstable.BlockManager)
        if err != nil {
            it.err, it.finished = err, true
            return record.Record{}, false
        }
        ve, err := DeserializeValueEntry(vb)
        if err != nil {
            it.err, it.finished = err, true
            return record.Record{}, false
        }

		if ve.Tombstone {
			continue
		}

        return record.Record{
            Key: key,
            Value: ve.Value,
            Tombstone: ve.Tombstone,
            Timestamp: ve.Timestamp,
        }, true
	}

	it.finished = true
	return record.Record{}, false
}


func (it *sstableIterator) Stop() {
    it.finished = true
}

func (sstable SSTableManager)newIterator(key string, done func(key string) bool) (*sstableIterator, error) {
	footerBlock := sstable.FileOffset / BlockSize
	footer, err := DeserializeFooter(fragment.SstableRead(footerBlock, sstable.Path, sstable.BlockManager))
	if err != nil{
		return nil, err
	}

	var pos uint64

	if key != ""{
		_, seekPos, present, _, err := sstable.Seek(key)

		if err != nil{
			return nil, err
		}

		if !present {
			return nil, nil
		}

		pos = seekPos
	} else {
		pos = footer.IndexOffset.Start
	}
	
	return &sstableIterator{
		sstable: &sstable,
		end: footer.IndexOffset.End,
		pos: pos,
		done: done,
		finished: false,
		err: nil,
	}, nil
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