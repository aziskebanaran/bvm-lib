package types

// UTXO Universal: Menggabungkan Koin & Item Game (Otot dari Nexus)
type UTXO struct {
    TxID      string `json:"tx_id" msgpack:"tx_id"`
    Index     int    `json:"index" msgpack:"index"`
    Address   string `json:"address" msgpack:"address"` // Alamat 0x Jenderal
    Symbol    string `json:"symbol" msgpack:"symbol"`
    Amount    uint64 `json:"amount" msgpack:"amount"`

    // --- Atribut Game (Amunisi dari Nexus) ---
    AssetID   string `json:"asset_id" msgpack:"asset_id"`
    Metadata  string `json:"metadata" msgpack:"metadata"`
    Type      string `json:"type" msgpack:"type"` // "COIN" atau "GAME_ITEM"

    Status    string `json:"status" msgpack:"status"`
    Timestamp int64  `json:"timestamp" msgpack:"timestamp"`
}

// TokenMetadata: Identitas Token (Identitas xbank)
// 🚩 Struktur ini WAJIB ada agar interface.go tidak error
type TokenMetadata struct {
    Symbol      string `json:"symbol" msgpack:"symbol"`
    Owner       string `json:"owner" msgpack:"owner"`
    TotalSupply uint64 `json:"total_supply" msgpack:"total_supply"`
    IsFrozen    bool   `json:"is_frozen" msgpack:"is_frozen"`
}

// Struktur Logistik untuk Sinkronisasi (Otot dari Nexus)
type Input struct {
    PrevTxID  string `json:"prev_txid" msgpack:"prev_txid"`
    Index     int    `json:"index" msgpack:"index"`
    Signature string `json:"signature" msgpack:"signature"`
}

type Output struct {
    To     string `json:"to" msgpack:"to"`
    Amount uint64 `json:"amount" msgpack:"amount"`
}

type Transaction struct {
    ID        string   `json:"id" msgpack:"id"`
    Inputs    []Input  `json:"inputs" msgpack:"inputs"`
    Outputs   []Output `json:"outputs" msgpack:"outputs"`
    Fee       uint64   `json:"fee" msgpack:"fee"`
    Timestamp int64    `json:"timestamp" msgpack:"timestamp"`
}
