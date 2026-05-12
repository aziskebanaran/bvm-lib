package core_types

// Account: Identitas tunggal penghuni BVM
type Account struct {
    Address  string  `json:"address"`
    Username string  `json:"username"`

    Balances map[string]uint64 `json:"balances"`

    Nonce    uint64  `json:"nonce"`
    // Tambahkan ini untuk keamanan & identitas
    IsContract bool   `json:"is_contract"` // Pembeda user biasa vs Smart Contract
    Status     string `json:"status"`      // "active", "frozen", "migrated"
}

type Block struct {
    // --- KELOMPOK 1: FIXED-SIZE (ANGKA) ---
    Version      int32         `json:"version"`
    Index        int64         `json:"index"`
    Timestamp    int64         `json:"timestamp"`
    Difficulty   int32         `json:"difficulty"`
    Nonce        int32         `json:"nonce"`
    Reward       uint64        `json:"reward"`
    TotalFee     uint64        `json:"total_fee"`

    // --- KELOMPOK 2: VARIABLE-SIZE (STRING) ---
    PrevHash     string        `json:"prev_hash"`
    MerkleRoot   string        `json:"merkle_root"`
    Miner        string        `json:"miner"`
    MinerName    string        `json:"miner_name"`
    StateRoot    string        `json:"state_root"`

    // --- DATA TAMBAHAN (TIDAK MASUK HASH) ---
    Hash         string        `json:"hash"`
    Transactions []Transaction `json:"transactions"`
    ParentHash   string        `json:"parent_hash"`
    Size         int           `json:"size"`
}

type NodeStatus struct {
    Status           string  `json:"status"`
    Height           int64   `json:"height"`
    LatestHash       string  `json:"latest_hash"`
    LastBlockTimestamp int64 `json:"last_block_timestamp"`

    Difficulty       int32   `json:"difficulty"`
    Reward           uint64  `json:"reward"`

    TotalSupply      uint64  `json:"total_supply"`
    TotalBurned      uint64  `json:"total_burned"`
    StateRoot        string  `json:"state_root"` // 👈 TAMBAHKAN INI (Wajib untuk WASM)

    TargetDifficulty int     `json:"target_difficulty"`
    PeerCount        int     `json:"peer_count"`
    ValidatorCount   int     `json:"validator_count"`
    Version          int32   `json:"version"`     // 👈 UBAH STRING KE INT (Biar sama dengan Block)

    InFlight         int64   `json:"in_flight"`
}


type WalletState struct {
    Address        string `json:"address"`
    // 🚩 TAMBAHKAN INI: Untuk mapping identitas ganda (BVM <-> ETH)
    MappedAddress  string `json:"mapped_address,omitempty"` 
    Username       string `json:"username,omitempty"`

    BalanceAtomic  uint64 `json:"balance_atomic"`
    BalanceDisplay string `json:"balance_display"`
    Nonce          uint64 `json:"nonce"`
    Symbol         string `json:"symbol"`
    
    // 🚩 TAMBAHKAN INI: Untuk statistik visual di Wallet
    UTXOCount      int    `json:"utxo_count"`      // "5 Keping"
    ActivityCount  int    `json:"activity_count"`  // "25 Transaksi"
    
    // 🚩 TAMBAHKAN INI: Untuk intelijen aktivitas terakhir
    LastSeen       int64  `json:"last_seen"`       // "2026-05-09 01:43"
    LastMemo       string `json:"last_memo"`       // "Sent via Wallet Mobile"
    
    Status         string `json:"status,omitempty"`
}

// WASMContract: Blueprint untuk aplikasi yang berjalan di atas BVM
type WASMContract struct {
    ContractAddr string `json:"contract_addr"`
    Owner        string `json:"owner"`
    CodeHash     string `json:"code_hash"` // Hash dari Bytecode WASM
    StateRoot    string `json:"state_root"` // Snapshot data contract
}


type UserProfile struct {
    Username  string `json:"username"`
    Address   string `json:"address"`
    CreatedAt int64  `json:"created_at"`
    Tier      string `json:"tier"` // Misal: "Basic", "Pro", "Merchant"
}
