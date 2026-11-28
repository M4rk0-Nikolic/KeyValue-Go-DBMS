package lsm

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/record"

type Iterator interface {
	Next() bool 
	Record() Record
	Stop()
}