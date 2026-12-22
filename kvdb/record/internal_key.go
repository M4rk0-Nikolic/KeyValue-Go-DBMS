package record

import (
	"bytes"
	"encoding/binary"
	"errors"

	"github.com/twmb/murmur3"
)

var (
    ErrInvalidVarint = errors.New("record: invalid varint")
	ErrIncompleteEntry = errors.New("record: incomplete entry")
)

const (
	TimestampSize = 8
	InternalKeyTrailerSize = 8
	InternalKeySuffixSize = TimestampSize + InternalKeyTrailerSize
	SequenceBits = 56
	MaxSequence = (uint64(1) << SequenceBits) - 1
)

type ValueType uint8

const (
	TypeValue ValueType = iota
	TypeDeletion
	TypeMerge
	TypeRangeDeletion
	TypeBlobIndex
	TypeTTL
)

type InternalKey struct {
	UserKey []byte
	Timestamp uint64 // Milliseconds since Unix Epoch
	Sequence uint64 // 7 byte sequence number
	Type ValueType
}

type Entry struct {
	Key   InternalKey
	Value []byte
}

func (k InternalKey) Trailer() uint64{
	return (k.Sequence << 8) | uint64(k.Type)
}

func (k InternalKey) Encode() []byte{
	buf := make([]byte, len(k.UserKey) + InternalKeySuffixSize)
	copy(buf, k.UserKey)
	binary.LittleEndian.PutUint64(buf[len(k.UserKey):], k.Timestamp)
	binary.LittleEndian.PutUint64(buf[len(k.UserKey)+TimestampSize:], k.Trailer())
	return buf
}

func (k InternalKey) Hash() uint32{
	return murmur3.Sum32(k.UserKey)
}

func DecodeInternalKey(data []byte) (InternalKey, error) {
	if len(data) < InternalKeySuffixSize {
		return InternalKey{}, errors.New("record: internal key too short")
	}

	keyLen := len(data) - InternalKeySuffixSize
	UserKey := data[:keyLen]
	Timestamp := binary.LittleEndian.Uint64(data[keyLen : keyLen+TimestampSize])
	Trailer := binary.LittleEndian.Uint64(data[keyLen+TimestampSize:])

	return InternalKey{
		UserKey: UserKey,
		Timestamp: Timestamp,
		Sequence: (Trailer >> 8),
		Type: ValueType(Trailer & 0xff),
	}, nil
}

// UserKey ASCENDING, Timestamp DESCENDING, Sequence DESCENDING, Type DESCENDING
func CompareInternalKeys(a, b InternalKey) int { // int = 0 if same; -1 if a < b; +1 if a > b
	if c := bytes.Compare(a.UserKey, b.UserKey); c != 0{
		return c
	}

	switch {
	case a.Timestamp > b.Timestamp:
		return -1
	case a.Timestamp < b.Timestamp:
		return 1
	}

	at, bt := a.Trailer(), b.Trailer()
	switch {
	case at > bt:
		return -1
	case at < bt:
		return 1
	default:
		return 0
	}
}

func (k InternalKey) Valid() bool{
	return k.Sequence <= MaxSequence
}

func (k InternalKey) VisibleAt(timestamp, sequence uint64) bool {
	if k.Timestamp != timestamp {
		return k.Timestamp < timestamp
	}
	return k.Sequence <= sequence
}

func (e Entry) Encode() []byte {
    key := e.Key.Encode()
    out := binary.AppendUvarint([]byte{}, uint64(len(key)))
    out = append(out, key...)
    out = binary.AppendUvarint(out, uint64(len(e.Value)))
    out = append(out, e.Value...)
    return out
}

func DecodeEntry(data []byte) (Entry, int, error) {
	keyLen, n := binary.Uvarint(data)
	if n == 0 {
		return Entry{}, 0, ErrIncompleteEntry
	}
	if n < 0 {
		return Entry{}, 0, ErrInvalidVarint
	}

	offset := n
	if keyLen > uint64(len(data)-offset) {
		return Entry{}, 0, ErrIncompleteEntry
	}

	keyEnd := offset + int(keyLen)
	key, err := DecodeInternalKey(data[offset:keyEnd])
	if err != nil {
		return Entry{}, 0, err
	}
	offset = keyEnd

	valueLen, n := binary.Uvarint(data[offset:])
	if n == 0 {
		return Entry{}, 0, ErrIncompleteEntry
	}
	if n < 0 {
		return Entry{}, 0, ErrInvalidVarint
	}
	offset += n

	if valueLen > uint64(len(data)-offset) {
		return Entry{}, 0, ErrIncompleteEntry
	}

	valueEnd := offset + int(valueLen)
	value := append([]byte(nil), data[offset:valueEnd]...)

	return Entry{
		Key:   key,
		Value: value,
	}, valueEnd, nil
}