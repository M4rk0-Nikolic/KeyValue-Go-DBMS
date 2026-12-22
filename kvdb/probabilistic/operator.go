package probabilistic

type Operator interface {
    FullMerge(key, base []byte, hasBase bool, operands [][]byte) ([]byte, bool, error)

    PartialMerge(key []byte, operands [][]byte) ([]byte, bool, error)
}