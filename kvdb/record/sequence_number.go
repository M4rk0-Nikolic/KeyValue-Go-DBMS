package record

import (
	"sync"
)

type SequenceNumber struct {
	n uint64
	mu sync.Mutex
}

func (s *SequenceNumber) Next() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	return s.n
}

func (s *SequenceNumber) Set(n uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n = n
	return
}