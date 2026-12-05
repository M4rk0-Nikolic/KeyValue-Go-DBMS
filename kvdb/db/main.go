package main

import (
	"fmt"
)

func main() {
	manager := bm.NewBlockManager()
	wal := wal.NewSegWAL()

	engine := engine.Engine{
		BlockManager: manager,
		WAL: wal,
	}

}