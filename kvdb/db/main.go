package main

import "github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/kvdb/bm"

func main() {
	manager := bm.NewBlockManager()
	wal := wal.NewSegWAL()

	db := db.DB{
		BlockManager: manager,
		WAL:          wal,
	}

}
