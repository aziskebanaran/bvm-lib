package crypto

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"math/big"

	"github.com/aziskebanaran/bvm-lib/core-types"
	"github.com/tyler-smith/go-bip39"
)

type BVMWallet struct {
        Mnemonic     string `json:"mnemonic,omitempty"`
        PrivateKey   string `json:"private_key"`
        PublicKey    string `json:"public_key"`
        Address      string `json:"address"`       // bvmf...
        EthAddress   string `json:"eth_address"`   // 0x...
        NexusAddress string `json:"nexus_address"` // nexus_...
}

// GenerateMnemonic: Membuat 12 kata rahasia (Offline)
func GenerateMnemonic() (string, error) {
	entropy, err := bip39.NewEntropy(128)
	if err != nil { return "", err }
	return bip39.NewMnemonic(entropy)
}

// CreateFromMnemonic: Menurunkan kunci dari Mnemonic (Offline)
func CreateFromMnemonic(mnemonic string, index int) (*BVMWallet, error) {
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, fmt.Errorf("mnemonic tidak valid")
	}

	seed := bip39.NewSeed(mnemonic, "")
	combined := append(seed, []byte(fmt.Sprintf("%d", index))...)
	hashPriv := sha256.Sum256(combined)

	privKey := new(ecdsa.PrivateKey)
	privKey.Curve = elliptic.P256()
	privKey.D = new(big.Int).SetBytes(hashPriv[:])
	privKey.PublicKey.X, privKey.PublicKey.Y = privKey.Curve.ScalarBaseMult(hashPriv[:])

	privBytes, _ := x509.MarshalECPrivateKey(privKey)
	pubBytes, _ := x509.MarshalPKIXPublicKey(&privKey.PublicKey)

        pubHex := hex.EncodeToString(pubBytes)

        return &BVMWallet{
                Mnemonic:     mnemonic,
                PrivateKey:   hex.EncodeToString(privBytes),
                PublicKey:    pubHex,
                Address:      GenerateAddress(pubBytes),
                EthAddress:   GenerateEthAddress(pubHex),
                NexusAddress: GenerateNexusAddress(pubHex),
        }, nil
}

// SignTransaction: Menandatangani transaksi dari core-types (Murni Matematika)
func (w *BVMWallet) SignTransaction(tx core_types.Transaction) (string, error) {
	hashBytes, err := tx.CalculateHash()
	if err != nil { return "", err }

	privBytes, _ := hex.DecodeString(w.PrivateKey)
	rawPriv, err := x509.ParseECPrivateKey(privBytes)
	if err != nil { return "", err }

	// Gunakan standar ASN1 P256 BVM
	sig, err := ecdsa.SignASN1(rand.Reader, rawPriv, hashBytes)
	if err != nil { return "", err }

	return hex.EncodeToString(sig), nil
}

