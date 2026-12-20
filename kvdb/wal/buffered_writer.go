package wal

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/record"

type EntryBuffer struct {
	buffer chan chan record.Entry // each request carries its own reply channel
}
 
func NewChan() *Chan {
	c := &Chan{requests: make(chan chan record.Entry)}
	go c.run()
	return c
}
 
func (c *Chan) run() {
	var record record.Entry
	for _, reply := range c.requests {
		err := Append(record)
		reply <- n
	}
}
 
func (c *Chan) Next() uint64 {
	reply := make(chan uint64, 1)
	c.requests <- reply
	return <-reply
}
 
func (c *Chan) Close() { close(c.requests) }