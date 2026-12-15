package db

import (
	"errors"
	"fmt"
	//"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/config"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/wal"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/lsm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/blob"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/memtable"
)

// var ConsoleOrServer bool = config.Global

// Keyspaces should have their own memtables, LSM trees etc. (According to the specifications)
// So probably create multiple instances of DB struct or something?
// data/
//	defualt/ <- defualt keyspace
//		wal/
//		sstable/
//		blobs/
//		MANIFEST
//	otherkeyspace/

type DBManager struct {
    root string
    dbs  map[string]*DB
}

type DB struct {
	Keyspace     string
    BlockManager *bm.BlockManager
    WAL          *wal.SegWAL
    Memtable     *memtable.Memtable
    LSM          *lsm.LSMTree
    Blobs        *blob.BLOBManager
}

//
// Basic commands
//
func (d *DB) Get(key string, keyspace string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) Put(key string, value any, ttl int, keyspace string) error{
	var valueBytes []byte

	switch v := value.(type){
	case string:
		valueBytes = []byte(v)
	case []byte:
		valueBytes = v
	default:
		return errors.New("Incorrect type passed to value parameter. PUT only supports string or []byte value types.")
	}

	fmt.Println(valueBytes)
	
	return nil
}

func (d *DB) Delete(key any, keyspace string) error{
	var keyBytes []byte

	switch v := key.(type){
	case string:
		keyBytes = []byte(v)
	case []byte:
		keyBytes = v
	default:
		return errors.New("Incorrect type passed. Delete only supports string or []byte types.")
	}

	fmt.Println(keyBytes)
	
	return nil
}

//
// Iterators
//
func (d *DB) PREFIX_SCAN(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) RANGE_SCAN(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) PREFIX_ITERATE(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) RANGE_ITERATE(key string) ([]byte, error){

	return []byte{}, nil
}

//
// Transactive Batch commands
//
func (d *DB) BATCH_WRITE(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) DELETE_RANGE(key string) ([]byte, error){

	return []byte{}, nil
}

//
// Probabalistic commands
//
func (d *DB) BF_CREATE(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) CMS_CREATE(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) HLL_CREATE(key string) ([]byte, error){

	return []byte{}, nil
}

func (d *DB) SIMHASH_CREATE(key string) ([]byte, error){

	return []byte{}, nil
}