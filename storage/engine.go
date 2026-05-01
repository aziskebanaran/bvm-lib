package storage

import (
    "github.com/syndtr/goleveldb/leveldb"
    "github.com/syndtr/goleveldb/leveldb/util"
    "github.com/syndtr/goleveldb/leveldb/opt"
    "github.com/syndtr/goleveldb/leveldb/filter"
    "github.com/vmihailenco/msgpack/v5"
)

// KVStore: Nama baru agar lebih universal (Key-Value Store)
type KVStore struct {
    db *leveldb.DB
}

func NewKVStore(path string, cacheMB int) (*KVStore, error) {
    options := &opt.Options{
        Compression:            opt.SnappyCompression,
        BlockCacheCapacity:     cacheMB * opt.MiB,
        Filter:                 filter.NewBloomFilter(10),
        OpenFilesCacheCapacity: 50,
    }
    db, err := leveldb.OpenFile(path, options)
    if err != nil {
        return nil, err
    }
    return &KVStore{db: db}, nil
}

// 🚩 FUNGSI INTI: Sekarang menerima interface{} umum
func (s *KVStore) Put(key string, value interface{}) error {
    data, err := msgpack.Marshal(value)
    if err != nil {
        return err
    }
    return s.db.Put([]byte(key), data, nil)
}

func (s *KVStore) Get(key string, target interface{}) error {
    data, err := s.db.Get([]byte(key), nil)
    if err != nil {
        return err
    }
    return msgpack.Unmarshal(data, target)
}

// 🚩 PREFIX SCAN: Sangat berguna untuk library mandiri
func (s *KVStore) ScanPrefix(prefix string, handler func(key string, value []byte) error) error {
    iter := s.db.NewIterator(util.BytesPrefix([]byte(prefix)), nil)
    defer iter.Release()
    for iter.Next() {
        if err := handler(string(iter.Key()), iter.Value()); err != nil {
            return err
        }
    }
    return iter.Error()
}

func (s *KVStore) Close() error { return s.db.Close() }
