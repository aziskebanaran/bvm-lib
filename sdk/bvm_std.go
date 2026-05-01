//go:build !wasm
package sdk

import "fmt"

// Sesuai perintah Jenderal: Kita sisakan tanda tangan fungsinya saja (Interface)
// Logika panggil client/wallet tetap berada di level aplikasi (Core/CLI)

func RegisterNexus(id, owner, token string, stake uint64) bool {
    fmt.Printf("🌐 [SDK-STD] Mock Register Nexus: %s\n", id)
    return true
}

func Transfer(from, to string, amount uint64, symbol string) bool { return true }
func GetCaller() string { return "std_caller" }
func Emit(tag, message string) { fmt.Printf("📝 [EVENT] %s: %s\n", tag, message) }

func GetState(key string, value interface{}) error { return nil }
func PutState(key string, val uint64) { }
func GetBlockHeight() uint64 { return 1 }
func GetMethod() string { return "init" }

// --- GAME & INVENTORY SDK ---

// AddItemToPlayer: Menambah barang ke tas pemain melalui kontrak
func AddItemToPlayer(playerID string, itemID string, qty uint64) bool {
    fmt.Printf("📦 [SDK] Menambahkan item %s sebanyak %d ke %s\n", itemID, qty, playerID)
    return true // Di mode dummy/std selalu sukses
}

// GetPlayerInventory: Mengambil data tas pemain untuk dicek di kontrak
func GetPlayerInventory(playerID string) string {
    return "{}" // Mengembalikan JSON kosong di mode dummy
}

// CraftItemOnChain: Memanggil fungsi perakitan barang melalui blockchain
func CraftItemOnChain(playerID string, recipeID string) bool {
    return true
}
