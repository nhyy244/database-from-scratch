package db0601

import (
	"encoding/binary"
	"errors"
	"os"
)

type SortedKV interface {
	Size() int
	Iter() (SortedKVIter, error)
}

type SortedKVIter interface {
	Valid() bool
	Key() []byte
	Val() []byte
	Next() error
	Prev() error
}

type SortedFile struct {
	FileName string
	fp       *os.File
}

func (file *SortedFile) Close() error {
	return file.fp.Close()
}

func (file *SortedFile) CreateFromSorted(kv SortedKV) (err error) {
	kvIter, err := kv.Iter()
	if err != nil {
		return err
	}
	kvSize := kv.Size()
	if !kvIter.Valid() {
		return errors.New("iter not valid")
	}

	header := make([]byte, 8+8*kvSize)
	binary.LittleEndian.PutUint64(header[0:8], uint64(kvSize))

	var body []byte
	for i := range kvSize {
		key := kvIter.Key()
		val := kvIter.Val()

		entryStart := len(header) + len(body)
		binary.LittleEndian.PutUint64(header[8+8*i:], uint64(entryStart))

		body = binary.LittleEndian.AppendUint32(body, uint32(len(key)))
		body = binary.LittleEndian.AppendUint32(body, uint32(len(val)))
		body = append(body, key...)
		body = append(body, val...)

		if err = kvIter.Next(); err != nil {
			return err
		}
	}

	fp, err := os.Create(file.FileName)
	if err != nil {
		return err
	}
	file.fp = fp
	_, err = fp.Write(append(header, body...))
	return err
}

// QzBQWVJJOUhU https://trialofcode.org/
