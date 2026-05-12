package crypto

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestDeterministicWallet(t *testing.T) {
	// 1. Mnemonic Standar (12 kata yang valid secara checksum)
	// Gunakan mnemonic ini untuk pengujian permanen
	mnemonic := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	
	// 2. Generate Wallet (Index 0)
	w1, err := CreateFromMnemonic(mnemonic, 0)
	if !assert.NoError(t, err) {
		t.Fatalf("Gagal membuat wallet 1: %v", err)
	}
	
	w2, err := CreateFromMnemonic(mnemonic, 0)
	if !assert.NoError(t, err) {
		t.Fatalf("Gagal membuat wallet 2: %v", err)
	}

	// 3. Verifikasi Konsistensi
	assert.Equal(t, w1.Address, w2.Address, "Alamat Native harus deterministik")
	assert.Equal(t, w1.EthAddress, w2.EthAddress, "Alamat ETH harus deterministik")
	assert.Equal(t, w1.NexusAddress, w2.NexusAddress, "Alamat Nexus harus deterministik")
	assert.Equal(t, w1.PrivateKey, w2.PrivateKey, "Private Key harus sama")
	
	// 4. Test Diferensiasi Index (Index 0 vs Index 1 harus beda)
	w3, _ := CreateFromMnemonic(mnemonic, 1)
	assert.NotEqual(t, w1.Address, w3.Address, "Index berbeda harus menghasilkan alamat berbeda")

	t.Logf("✅ Validasi Sukses!")
	t.Logf("BVM  Addr: %s", w1.Address)
	t.Logf("ETH  Addr: %s", w1.EthAddress)
	t.Logf("NEXUS Addr: %s", w1.NexusAddress)
}
