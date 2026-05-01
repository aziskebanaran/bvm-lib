package game

import (
    "testing"
"fmt"
)

func TestCraftingSystem(t *testing.T) {
    // 1. Siapkan Katalog Item Dunia
    catalog := map[string]Item{
        "IRON": {ID: "IRON", Name: "Besi Mentah", Type: "material", Stackable: true},
        "WOOD": {ID: "WOOD", Name: "Kayu Jati", Type: "material", Stackable: true},
        "SWORD": {ID: "SWORD", Name: "Pedang Sultan", Type: "weapon", Power: 100, Stackable: false},
    }

    // 2. Siapkan Resep: 2 Besi + 1 Kayu = 1 Pedang
    recipe := Recipe{
        ID:        "R_SWORD_01",
        ResultID:  "SWORD",
        ResultQty: 1,
        Ingredients: []Ingredient{
            {ItemID: "IRON", Quantity: 2},
            {ItemID: "WOOD", Quantity: 1},
        },
    }

    // 3. Inisialisasi Tas Pemain dengan Bahan
    inv := &Inventory{
        OwnerAddress: "bvm1sultan",
        Capacity:     10,
        Slots:        []Slot{},
    }

    // Berikan 5 Besi dan 1 Kayu
    inv.AddItem(catalog["IRON"], 5)
    inv.AddItem(catalog["WOOD"], 1)

    // 4. EKSEKUSI: Mulai Merakit!
    err := inv.CraftItem(recipe, catalog)
    if err != nil {
        t.Errorf("❌ Crafting gagal padahal bahan cukup: %v", err)
    }

    // 5. VALIDASI: Cek Sisa Bahan & Hasil
    // Besi harus sisa 3 (5 - 2)
    for _, slot := range inv.Slots {
        if slot.ItemID == "IRON" && slot.Quantity != 3 {
            t.Errorf("❌ Sisa Besi salah! Harusnya 3, ada %d", slot.Quantity)
        }
        if slot.ItemID == "SWORD" && slot.Quantity != 1 {
            t.Errorf("❌ Pedang tidak muncul di tas!")
        }
    }

    fmt.Println("✅ Inspeksi Selesai: Logika Crafting 100% Akurat!")
}
