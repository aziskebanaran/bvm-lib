package game

import "fmt"

// Item: Struktur dasar sebuah barang
type Item struct {
    ID       string `msgpack:"id"`
    Name     string `json:"name"`
    Type     string `json:"type"`   // "weapon", "potion", "material"
    Power    int64  `json:"power"`  // Serangan atau jumlah penyembuhan
    Stackable bool  `json:"stack"`  // Bisa ditumpuk (seperti koin)?
}

// Slot: Tempat menyimpan item di dalam tas
type Slot struct {
    ItemID   string `msgpack:"item_id"`
    Quantity uint64 `msgpack:"qty"`
}

// Inventory: Tas milik pemain
type Inventory struct {
    OwnerAddress string `msgpack:"owner"`
    Capacity     int    `msgpack:"cap"`   // Maksimal jumlah slot (misal: 20)
    Slots        []Slot `msgpack:"slots"`
}

// Recipe: Resep untuk menciptakan item baru
type Recipe struct {
    ID          string         `json:"id"`
    ResultID    string         `json:"result_id"` // Item yang akan dihasilkan
    ResultQty   uint64         `json:"result_qty"`
    Ingredients []Ingredient   `json:"ingredients"` // Bahan yang dibutuhkan
}

type Ingredient struct {
    ItemID   string `json:"item_id"`
    Quantity uint64 `json:"qty"`
}

// AddItem: Rumus menambah barang ke tas
func (inv *Inventory) AddItem(item Item, qty uint64) error {
    // 1. Jika stackable, cari apakah item sudah ada di tas
    if item.Stackable {
        for i, slot := range inv.Slots {
            if slot.ItemID == item.ID {
                inv.Slots[i].Quantity += qty
                return nil
            }
        }
    }

    // 2. Jika tidak ada atau tidak stackable, cek kapasitas tas
    if len(inv.Slots) >= inv.Capacity {
        return fmt.Errorf("❌ Tas penuh, Jenderal!")
    }

    // 3. Masukkan ke slot baru
    inv.Slots = append(inv.Slots, Slot{ItemID: item.ID, Quantity: qty})
    return nil
}

func (inv *Inventory) RemoveItem(itemID string, qty uint64) error {
    for i, slot := range inv.Slots {
        if slot.ItemID == itemID {
            if slot.Quantity < qty {
                return fmt.Errorf("❌ Jumlah barang tidak cukup, Jenderal!")
            }
            inv.Slots[i].Quantity -= qty

            // Jika habis, hapus slotnya agar tas tidak kotor
            if inv.Slots[i].Quantity == 0 {
                inv.Slots = append(inv.Slots[:i], inv.Slots[i+1:]...)
            }
            return nil
        }
    }
    return fmt.Errorf("❌ Barang tidak ditemukan di tas")
}

// CraftItem: Fungsi utama untuk merakit barang
func (inv *Inventory) CraftItem(recipe Recipe, catalog map[string]Item) error {
    // 1. Validasi: Apakah semua bahan ada di tas?
    for _, ing := range recipe.Ingredients {
        found := false
        for _, slot := range inv.Slots {
            if slot.ItemID == ing.ItemID && slot.Quantity >= ing.Quantity {
                found = true
                break
            }
        }
        if !found {
            return fmt.Errorf("❌ Bahan kurang: %s, Jenderal!", ing.ItemID)
        }
    }

    // 2. Aksi: Bakar (Remove) semua bahan
    for _, ing := range recipe.Ingredients {
        _ = inv.RemoveItem(ing.ItemID, ing.Quantity) // Kita sudah buat RemoveItem sebelumnya
    }

    // 3. Finalisasi: Berikan hasil crafting ke pemain
    resultItem, ok := catalog[recipe.ResultID]
    if !ok {
        return fmt.Errorf("❌ Item hasil tidak terdaftar di katalog!")
    }

    return inv.AddItem(resultItem, recipe.ResultQty)
}
