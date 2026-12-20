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

// type Chan struct {
// 	requests chan chan uint64 // each request carries its own reply channel
// }
 
// func NewChan() *Chan {
// 	c := &Chan{requests: make(chan chan uint64)}
// 	go c.run()
// 	return c
// }
 
// func (c *Chan) run() {
// 	var n uint64
// 	for reply := range c.requests {
// 		n++
// 		reply <- n
// 	}
// }
 
// func (c *Chan) Next() uint64 {
// 	reply := make(chan uint64, 1)
// 	c.requests <- reply
// 	return <-reply
// }
 
// func (c *Chan) Close() { close(c.requests) }