package sstable

import (
    "encoding/binary"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/bm"
	"github.com/M4rk0-Nikolic/KeyValue-Go-DBMS/config"
)

var BlockSize uint64 = config.Global.BlockManager.BlockSizeInKB * 1024
