package sdk

import ()

// ContractStatus menentukan fase hidup kontrak
type ContractStatus string

const (
	ContractActive   ContractStatus = "ACTIVE"
	ContractPaused   ContractStatus = "PAUSED"
	ContractArchived ContractStatus = "ARCHIVED"
)

// SmartContract adalah struktur data utama yang disimpan di DB dengan prefix 'bvmc'
type SmartContract struct {
	Address     string         `json:"address"`      // Alamat 0x unik kontrak
	Creator     string         `json:"creator"`      // Alamat bvmf pencipta
	WasmHash    string         `json:"wasm_hash"`    // Hash dari file .wasm (untuk verifikasi)
	Status      ContractStatus `json:"status"`
	Balance     uint64         `json:"balance"`      // Saldo UTXO yang dikunci kontrak
	Created     int64          `json:"created_at"`
	Metadata    map[string]string `json:"metadata"`  // Info tambahan (nama, versi)
}
