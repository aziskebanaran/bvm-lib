package constants

// 🛡️ BVM GLOBAL CONSTANTS - THE UNIFIED DOCTRINE v1.1
// Standardized prefixes for addresses, database keys, and cross-chain mapping.

const (
	// ==========================================
	// 📍 1. ADDRESS PREFIXES (Visual Identifiers)
	// ==========================================
	AddrPrefix      = "bvmf" // f = Foundation (Main User Accounts)
	NodePrefix      = "bvmp" // p = Provider (Miner/Node Identity)
	ValidatorPrefix = "bvmv" // v = Validator (Staking/Governance)
	ContractPrefix  = "bvmc" // c = Contract (WASM Applications)
	AssetPrefix     = "bvma" // a = Asset (Custom Tokens/Factory)
	EthAddrPrefix   = "bvme" // e = Ethereum (Mapped ETH Addresses)

	// ==========================================
	// 🗄️ 2. DATABASE PREFIXES (The Master Ledger)
	// ==========================================

	// --- 🏛️ CORE DIALECT (READ-ONLY FOR NEXUS) ---
	// Ini adalah prefix asli dari bvm-core. Nexus menggunakan ini untuk 
	// sinkronisasi blok dan state tanpa merubah Core.
	DBAccPrefix    = "acc:"     // Saldo/Akun asli Core
	DBNoncePrefix  = "n:"       // Nonce asli Core
	DBBlockPrefix  = "b:"       // Blok asli Core
	DBTxPrefix     = "t:"       // Transaksi asli Core
	DBMetaPrefix   = "m:"       // Metadata asli Core
	CorePrefixUser = "user:"    // Profil user asli Core
	CorePrefixName = "username:" // Mapping username asli Core
	CorePrefixPub  = "pubkey:"   // Public key asli Core

	// --- 🛰️ NEXUS DIALECT (FULL CONTROL BY NEXUS) ---
	// Data tambahan yang hanya hidup di database Nexus untuk mendukung L2/UX.
	PrefixIdentity = "id:"      // Multi-Mapping (0x/nexus_/@) -> bvmf...
	PrefixName     = "name:"    // Display name (Nexus Side)
	PrefixState    = "s:"       // Nexus Cache State
	PrefixTX       = "tx:"      // Extended TX Info (Nexus Data)
	PrefixHistory  = "h:"       // Index Riwayat Alamat (Address -> []TX)
	PrefixVault    = "vault:"   // Data Brankas Nexus

	// --- 🎮 ASSET & GAME (L2/UTXO/WASM) ---
	PrefixUTXO     = "utxo:"    // Kepingan Aset
	PrefixInv      = "inv:"     // Inventory Item
	PrefixMarket   = "market:"  // Barang di Pasar
	DBWasmPrefix   = "w:"       // WASM State

	// --- 🌉 BRIDGE & DIPLOMACY ---
	PrefixBridgeTX = "br_tx:"   // Log Transaksi Luar (Idempotency)

	// --- 🤖 INFRASTRUCTURE ---
	DBStakingPrefix = "stk:"    // Staking Data
	DBStoragePrefix = "vlt:"    // Vault Metadata
	DBAIPrefix      = "ai:"     // AI-Agent Memory
)

// 🛰️ NETWORK METADATA
const (
	MainnetChainID  = "bvm-nexus-1"
	ProtocolVersion = "v1.1.0"
)
