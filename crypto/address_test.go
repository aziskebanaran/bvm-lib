package crypto

import (
	"testing"
	"github.com/aziskebanaran/bvm-lib/constants"
	"github.com/stretchr/testify/assert"
)

func TestAddressIntegrity(t *testing.T) {
	// 1. Test Penurunan Alamat Native BVM
	dummyPub := []byte("azis-kebanaran-p256-key-test")
	addr := GenerateAddress(dummyPub)

	assert.Equal(t, constants.AddrPrefix, addr[:4])
	assert.True(t, IsValidAddress(addr))

	// 2. Test Multi-Identity Generation (ETH & Nexus)
	t.Run("Multi-Identity Generation", func(t *testing.T) {
		pubHex := "04b9342f1f50f4a460c401340a6b7e0964119d846059d0422998a4d468e2f896b"
		
		ethAddr := GenerateEthAddress(pubHex)
		nexusAddr := GenerateNexusAddress(pubHex)

		// Cek format ETH
		assert.Equal(t, "0x", ethAddr[:2])
		assert.Len(t, ethAddr, 42) // 0x + 40 char hex

		// Cek format Nexus
		assert.Equal(t, "nexus_", nexusAddr[:6])
		assert.Contains(t, nexusAddr, ethAddr[2:]) // Nexus ID harus mengandung bagian hex ETH
		
		// Pastikan semua dianggap valid oleh sistem
		assert.True(t, IsValidAddress(ethAddr), "ETH Address harus valid")
		assert.True(t, IsValidAddress(nexusAddr), "Nexus Address harus valid")
	})

	// 3. Test Validasi Berbagai Tipe Alamat
	t.Run("Validasi Tipe Alamat", func(t *testing.T) {
		assert.True(t, IsValidAddress("bvmf1234567890abcdef")) // User
		assert.True(t, IsValidAddress("bvmp1234567890abcdef")) // Miner/Node
		assert.True(t, IsValidAddress("bvmc1234567890abcdef")) // Contract
		
		// Identitas Luar/Nexus
		assert.True(t, IsValidAddress("0x71C7656EC7ab88b098defB751B7401B5f6d8976F")) 
		assert.True(t, IsValidAddress("nexus_71C7656EC7ab88b098defB751B7401B5f6d8976F"))

		// Alamat Palsu/Ilegal
		assert.False(t, IsValidAddress("bitcoin:1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"))
		assert.False(t, IsValidAddress("bvm")) // Terlalu Pendek
	})
}

func BenchmarkAddressGeneration(b *testing.B) {
	pub := []byte("benchmarking-speed-of-aziskebanaran-crypto")
	pubHex := "04b9342f1f50f4a460c401340a6b7e0964119d846059d0422998a4d468e2f896b"

	b.Run("NativeAddress", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			GenerateAddress(pub)
		}
	})

	b.Run("EthAddress", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			GenerateEthAddress(pubHex)
		}
	})
}
