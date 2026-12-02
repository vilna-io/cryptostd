package bip

import (
	"crypto/sha256"

	"github.com/btcsuite/btcd/address/v2/base58"
	"github.com/btcsuite/btcd/btcec/v2"
	"golang.org/x/crypto/sha3"
)

// Tron address constants.
const (
	TronMainnetPrefix = 0x41
	TronChecksumSize  = 4 // Base58Check checksum size
)

// Tron generates a standard Tron address from a derived public key.
// Derivation path structure (commonly used):
//
//	m / 44' / 195' / account' / change / index
//
// Address characteristics:
//   - Format: Base58Check encoded
//   - Network prefix: 0x41 for mainnet
//   - Length: 34 characters (Base58Check encoded)
//   - Based on Ethereum-style 20-byte address derived from public key
func Tron(pub *btcec.PublicKey) (string, error) {
	// Ethereum-style hash of the uncompressed public key
	pubBytes := pub.SerializeUncompressed()[1:] // skip 0x04 prefix
	hash := sha3.NewLegacyKeccak256()
	hash.Write(pubBytes)
	keccak := hash.Sum(nil)

	// Take last 20 bytes
	address := append([]byte{TronMainnetPrefix}, keccak[12:]...)

	// Compute checksum (SHA256(SHA256(address))) and append 4 bytes
	checksum := sha256.Sum256(address)
	checksum = sha256.Sum256(checksum[:])
	address = append(address, checksum[:TronChecksumSize]...)

	return base58.Encode(address), nil
}
