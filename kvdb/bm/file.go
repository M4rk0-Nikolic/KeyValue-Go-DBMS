package bm

func (bm *BlockManager) ReadFile(path string, offset int, size int) ([]byte, error){
	firstBlock := uint64(offset) / BlockSize
	firstBlockOffset := BlockSize - (uint64(offset) % BlockSize)
	lastBlock := (uint64(offset)+uint64(size)) / BlockSize
	lastBlockOffset := (uint64(offset)+uint64(size)) % BlockSize

	payload := make([]byte, uint64(size))
	ptr := 0

	first, err := bm.ReadBlock(path, uint64(firstBlock))
	copy(payload[ptr:], first[firstBlockOffset:])
	ptr += len(first[firstBlockOffset:])
	if err != nil { return []byte{}, err }

	var block []byte
	for firstBlock < lastBlock{
		firstBlock++
		block, err = bm.ReadBlock(path, uint64(firstBlock))
		if err != nil { return []byte{}, err }

		copy(payload[ptr:], block)
		ptr += int(BlockSize)
	}

	first, err = bm.ReadBlock(path, uint64(lastBlock))
	copy(payload[ptr:], first[lastBlockOffset:])
	if err != nil { return []byte{}, err }

	return payload, nil
}

func (bm *BlockManager) WriteFile(path string, offset int, payload []byte) error{
	firstBlock := uint64(offset) / BlockSize
	firstBlockOffset := BlockSize - (uint64(offset) % BlockSize)
	lastBlock := (uint64(offset) + uint64(len(payload))) / BlockSize
	lastBlockOffset := (uint64(offset) + uint64(len(payload))) % BlockSize

	ptr := 0

	first, err := bm.ReadBlock(path, uint64(firstBlock))
	if err != nil { return err }
	copy(first[firstBlockOffset:], payload[ptr:])
	err = bm.WriteBlock(path, uint64(firstBlock), first, false)
	if err != nil { return err }
	ptr += int(firstBlockOffset)

	for firstBlock < lastBlock{
		err = bm.WriteBlock(path, uint64(firstBlock), payload[ptr:ptr+int(BlockSize)], false)
		if err != nil { return err }
		ptr += int(BlockSize)
	}

	last, err := bm.ReadBlock(path, uint64(lastBlock))
	if err != nil { return err }
	copy(last[:lastBlockOffset], payload[ptr:])
	err = bm.WriteBlock(path, uint64(lastBlock), last, true)
	if err != nil { return err }

	return nil
}