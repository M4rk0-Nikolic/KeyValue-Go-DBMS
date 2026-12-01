package fragment

const (
	CrcSize = 4
	SizeSize = 2
	TypeSize = 1
	Total = CrcSize + SizeSize + TypeSize
)

type FragmentType uint8

const (
	Full FragmentType = 0
	Start FragmentType = 1
	Middle FragmentType = 2
	End FragmentType = 3
)

type Fragment struct {
	CRC uint32
	Size uint16
	Type FragmentType
	Payload []byte
}
