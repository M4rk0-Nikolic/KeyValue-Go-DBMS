package sstable

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sort"
)

var (
	ErrInvalidMetaEntryName = errors.New("sstable: meta index entry has empty name")
	ErrDuplicateMetaEntry = errors.New("sstable: duplicate meta index entry")
	ErrMetaIndexNotSorted = errors.New("sstable: meta index entries not sorted")
	ErrCorruptedMetaIndex = errors.New("sstable: corrupted meta index")
)

type uvarintReader struct {
	data []byte
	pos  int
}

func (r *uvarintReader) uvarint() (uint64, error) {
	if r.pos >= len(r.data) {
		return 0, ErrInvalidUvarInt
	}

	v, n := binary.Uvarint(r.data[r.pos:])
	if n <= 0 {
		return 0, ErrInvalidUvarInt
	}

	r.pos += n
	return v, nil
}

func (r *uvarintReader) next(n uint64) ([]byte, error) {
	if r.pos > len(r.data) || n > uint64(len(r.data)-r.pos) {
		return nil, ErrCorruptedMetaIndex
	}

	out := r.data[r.pos : r.pos+int(n)]
	r.pos += int(n)
	return out, nil
}

func EncodeMetaIndex(entries []MetaIndexEntry) ([]byte, error) {
	sorted := append([]MetaIndexEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Name < sorted[j].Name
	})

	buf := binary.AppendUvarint(nil, uint64(len(sorted)))
	for i, entry := range sorted {
		if entry.Name == "" {
			return nil, ErrInvalidMetaEntryName
		}
		if i > 0 && sorted[i-1].Name == entry.Name {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateMetaEntry, entry.Name)
		}

		buf = binary.AppendUvarint(buf, uint64(len(entry.Name)))
		buf = append(buf, entry.Name...)
		buf = entry.Handle.AppendTo(buf)
	}

	return buf, nil
}

func DecodeMetaIndex(payload []byte) ([]MetaIndexEntry, error) {
	r := uvarintReader{data: payload}

	count, err := r.uvarint()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorruptedMetaIndex, err)
	}
	if count > uint64(len(payload)) {
		return nil, ErrCorruptedMetaIndex
	}

	entries := make([]MetaIndexEntry, 0, int(count))
	for i := uint64(0); i < count; i++ {
		nameLen, err := r.uvarint()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrCorruptedMetaIndex, err)
		}
		if nameLen == 0 {
			return nil, ErrInvalidMetaEntryName
		}

		nameBytes, err := r.next(nameLen)
		if err != nil {
			return nil, err
		}
		name := string(nameBytes)

		if len(entries) > 0 {
			prev := entries[len(entries)-1].Name
			if name == prev {
				return nil, fmt.Errorf("%w: %q", ErrDuplicateMetaEntry, name)
			}
			if name < prev {
				return nil, ErrMetaIndexNotSorted
			}
		}

		offset, err := r.uvarint()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrCorruptedMetaIndex, err)
		}
		size, err := r.uvarint()
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrCorruptedMetaIndex, err)
		}

		entries = append(entries, MetaIndexEntry{
			Name:   name,
			Handle: BlockHandle{Offset: offset, Size: size},
		})
	}

	if r.pos != len(payload) {
		return nil, ErrCorruptedMetaIndex
	}

	return entries, nil
}
	