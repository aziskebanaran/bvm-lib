package sdk

import (
	"github.com/aziskebanaran/bvm-lib/storage" // Jalur hukum database tunggal
)

// BVMContractInterface mendefinisikan standar fungsi yang harus ada di WASM
type BVMContractInterface interface {
	Init(ctx Context, params []byte) error
	Execute(ctx Context, method string, params []byte) ([]byte, error)
	Query(ctx Context, method string, params []byte) ([]byte, error)
}

// Context menyediakan data lingkungan bagi kontrak saat dieksekusi
type Context struct {
	Sender       string `json:"sender"`
	ContractAddr string `json:"contract_addr"`
	BlockHeight  int64  `json:"block_height"`
	TxHash       string `json:"tx_hash"` 
	Timestamp    int64  `json:"timestamp"`
	GasLimit     uint64 `json:"gas_limit"`
}

// NativeContract adalah tipe fungsi untuk kontrak internal Go
type NativeContract func(ctx Context, params []byte) ([]byte, error)

// WASMEngine tidak perlu didefinisikan di sini jika Jenderal 
// sudah mendefinisikannya di pkg/vm/engine.go (di repositori Nexus).
// Namun jika ingin tetap di sini sebagai blueprint:
type WASMEngine struct {
	ContractPath   string
	DB             storage.BVMStore // 🚀 Menggunakan standar universal dari storage/interface.go
	NativeRegistry map[string]NativeContract
}
