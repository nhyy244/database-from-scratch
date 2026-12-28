package db0701

import (
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
)

type KVMetaStore struct {
	slots [2]KVMetaItem
	MultiClosers
}

type KVMetaItem struct {
	FileName string
	fp       *os.File
	data     KVMetaData
}

type KVMetaData struct {
	Version uint64
	SSTable string
}

func (meta *KVMetaStore) Open() error {
	for i := range meta.slots {
		fp, data, err := openMetafile(meta.slots[i].FileName)
		if err != nil {
			_ = meta.Close()
			return err
		}
		meta.slots[i].fp, meta.slots[i].data = fp, data
		meta.MultiClosers = append(meta.MultiClosers, fp)
	}
	return nil
}

func openMetafile(filename string) (fp *os.File, data KVMetaData, err error) {
	if fp, err = createFileSync(filename); err != nil {
		return nil, KVMetaData{}, err
	}
	if data, err = readMetaFile(fp); err != nil {
		_ = fp.Close()
		return nil, KVMetaData{}, err
	}
	return fp, data, nil
}

// serialization format: |length 8 bytes|version 8 bytes|sstable name (length bytes)|checksum 4 bytes|
func readMetaFile(fp *os.File) (data KVMetaData, err error) {
	if _, err = fp.Seek(0, io.SeekStart); err != nil {
		return KVMetaData{}, err
	}
	buf, err := io.ReadAll(fp)
	if err != nil {
		return KVMetaData{}, err
	}
	if len(buf) < 20 {
		return KVMetaData{}, nil
	}
	size := binary.LittleEndian.Uint64(buf[0:8])
	if uint64(len(buf)-20) < size {
		return KVMetaData{}, nil
	}
	end := 16 + size
	if crc32.ChecksumIEEE(buf[:end]) != binary.LittleEndian.Uint32(buf[end:end+4]) {
		return KVMetaData{}, nil
	}
	data.Version = binary.LittleEndian.Uint64(buf[8:16])
	data.SSTable = string(buf[16:end])
	return data, nil
}

func writeMetaFile(fp *os.File, data KVMetaData) error {
	end := 16 + len(data.SSTable)
	buf := make([]byte, end+4)
	binary.LittleEndian.PutUint64(buf[0:8], uint64(len(data.SSTable)))
	binary.LittleEndian.PutUint64(buf[8:16], data.Version)
	copy(buf[16:end], data.SSTable)
	binary.LittleEndian.PutUint32(buf[end:], crc32.ChecksumIEEE(buf[:end]))

	if _, err := fp.WriteAt(buf, 0); err != nil {
		return err
	}
	if err := fp.Truncate(int64(len(buf))); err != nil {
		return err
	}
	return fp.Sync()
}

func (meta *KVMetaStore) current() int {
	if meta.slots[0].data.Version > meta.slots[1].data.Version {
		return 0
	} else {
		return 1
	}
}

func (meta *KVMetaStore) Get() KVMetaData {
	return meta.slots[meta.current()].data
}

func (meta *KVMetaStore) Set(data KVMetaData) error {
	cur := meta.current()
	if err := writeMetaFile(meta.slots[1-cur].fp, data); err != nil {
		return err
	}
	meta.slots[1-cur].data = data
	return nil
}

// QzBQWVJJOUhU https://trialofcode.org/
