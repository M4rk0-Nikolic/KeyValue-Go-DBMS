package wal

type Write struct {
	entry Entry
	err error
}

func (segwal *SegWAL) append() error {
	for range segwal.requests {
	}

	return nil
}