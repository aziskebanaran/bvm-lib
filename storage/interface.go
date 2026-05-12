package storage

import (
	types "github.com/aziskebanaran/bvm-lib/core-types" // Gunakan types dari lib
)

// Batch adalah interface untuk operasi atomik (massal)
type Batch interface{}

// BVMStore adalah Konstitusi Data Tunggal untuk seluruh ekosistem BVM
type BVMStore interface {
	// --- Jalur High-Level (Kenyamanan Developer) ---
	Put(key string, value interface{}) error
	Get(key string, target interface{}) error
	Delete(key string) error

	// --- Jalur Low-Level (Kecepatan Mesin VM/SDK) ---
	// Fungsi ini akan secara otomatis memenuhi kriteria StorageEngine di SDK
	PutRaw(key []byte, value []byte) error
	GetRaw(key []byte) ([]byte, error)

	// --- Operasi Blockchain & Blok ---
	SaveBlock(block types.Block) error
	GetBlockByHeight(height int) (types.Block, error)
	GetLatestBlocks(limit int) ([]types.Block, error)
	LoadFullChain() ([]types.Block, error)

	// --- Fitur Pencarian & Indexing ---
	GetAddressHistory(addr string) ([]types.Transaction, error)
	PrefixScan(prefix string) ([][]byte, error)
	Scan(prefix string) (map[string]interface{}, error)

	// --- Operasi Batch (Kinerja Tinggi) ---
	NewBatch() Batch
	PutToBatch(batch Batch, key string, value interface{}) error
	PutHistoryToBatch(batch Batch, addr string, tx types.Transaction) error
	DeleteFromBatch(batch Batch, key string) error
	WriteBatch(batch Batch) error

	// --- Utilitas Sistem ---
	Close() error
}
