package utils

import (
	"fmt"
	"strings"
)

// BuildKey adalah mesin utama pembuat kunci database.
// Mesin ini punya proteksi agar tidak terjadi duplikasi prefix.
func BuildKey(prefix string, identifier string) string {
	cleanID := strings.TrimSpace(identifier)
	if cleanID == "" {
		return ""
	}

	// Proteksi: Jika identifier sudah mengandung prefix (copy-paste error), 
	// kita bersihkan agar tidak terjadi "id:id:@sultan"
	cleanID = strings.TrimPrefix(cleanID, prefix)

	return fmt.Sprintf("%s%s", prefix, cleanID)
}

// BuildNexusKey: Alias untuk mempertegas bahwa data ini disimpan di Database Nexus (L2)
func BuildNexusKey(prefix string, identifier string) string {
	return BuildKey(prefix, identifier)
}

// BuildCoreKey: Alias untuk mempertegas bahwa kita sedang menarik data dari Database Core (L1)
func BuildCoreKey(prefix string, identifier string) string {
	return BuildKey(prefix, identifier)
}

// BuildSubKey digunakan untuk data hirarkis (Inventory, UTXO, dll)
// Format: prefix + owner + separator + itemID (Contoh: inv:bvmf_123:ITEM_001)
func BuildSubKey(prefix string, owner string, itemID string) string {
	owner = strings.TrimSpace(owner)
	itemID = strings.TrimSpace(itemID)
	
	if owner == "" || itemID == "" {
		return ""
	}

	// Bersihkan prefix jika terbawa di owner
	owner = strings.TrimPrefix(owner, prefix)

	return fmt.Sprintf("%s%s:%s", prefix, owner, itemID)
}

// ParseKey mengambil identifier murni dengan membuang prefix-nya.
func ParseKey(fullKey string, prefix string) string {
	return strings.TrimPrefix(fullKey, prefix)
}
