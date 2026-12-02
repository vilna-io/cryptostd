package bip

import (
	"encoding/hex"

	"github.com/btcsuite/btcd/btcec/v2"
	"golang.org/x/crypto/sha3"
)

// Ethereum generates a standard Ethereum address from a derived public key.
// Derivation path structure (commonly used):
//
//	m / 44' / 60' / account' / change / index
//
// Address characteristics:
//   - Format: 20-byte EVM address
//   - Encoding: Hexadecimal, prefixed with "0x", EIP-55 letter case
//   - Length: 40 hex characters (plus "0x" prefix)
//   - Follows Ethereum yellow-paper definition: Keccak256(pubkey)[12:]
func Ethereum(pub *btcec.PublicKey) (string, error) {
	hash := sha3.NewLegacyKeccak256()
	hash.Write(pub.SerializeUncompressed()[1:]) // skip 0x04 prefix
	keccak := hash.Sum(nil)

	return "0x" + eip55(keccak[12:]), nil
}

// eip55 encodes 20 address bytes as 40 hex digits with EIP-55 letter case.
func eip55(address []byte) string {
	digits := []byte(hex.EncodeToString(address))

	hash := sha3.NewLegacyKeccak256()
	hash.Write(digits)
	checksum := hash.Sum(nil)

	for i, digit := range digits {
		if digit < 'a' {
			continue // digit, no case
		}

		nibble := checksum[i/2]
		if i%2 == 0 {
			nibble >>= 4
		}

		if nibble&0xf > 7 {
			digits[i] = digit - ('a' - 'A')
		}
	}

	return string(digits)
}
