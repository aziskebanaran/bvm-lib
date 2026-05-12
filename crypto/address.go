package crypto

import (
    "crypto/sha256"
    "encoding/hex"
    "fmt"
    "github.com/aziskebanaran/bvm-lib/constants"
)

// GenerateAddress: Rumus tunggal menciptakan alamat native BVM (bvmf...)
func GenerateAddress(pubKeyBytes []byte) string {
    hash := sha256.Sum256(pubKeyBytes)
    return fmt.Sprintf("%s%s", constants.AddrPrefix, hex.EncodeToString(hash[:10]))
}

// GenerateEthAddress: Standar baru untuk identitas 0x di Nexus
func GenerateEthAddress(pubKeyHex string) string {
    pubBytes, _ := hex.DecodeString(pubKeyHex)
    hash := sha256.Sum256(pubBytes)
    // 20 byte terakhir sesuai standar Ethereum
    return "0x" + hex.EncodeToString(hash[12:])
}

// GenerateNexusAddress: Identitas khusus untuk internal Nexus Gateway
func GenerateNexusAddress(pubKeyHex string) string {
    eth := GenerateEthAddress(pubKeyHex)
    return "nexus_" + eth[2:] // Menghilangkan 0x dan menggantinya dengan nexus_
}

// IsValidAddress: Sekarang mencakup validasi Nexus ID
func IsValidAddress(address string) bool {
    if len(address) < 5 { return false }
    
    // Cek prefix BVM Native
    for _, p := range []string{constants.AddrPrefix, constants.NodePrefix, constants.ContractPrefix} {
        if len(address) >= len(p) && address[:len(p)] == p { return true }
    }
    
    // Cek Identitas Nexus & ETH
    if address[:2] == "0x" || (len(address) > 6 && address[:6] == "nexus_") {
        return true
    }
    
    return false
}
