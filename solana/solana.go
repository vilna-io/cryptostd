package solana

import (
	"encoding/hex"
	"errors"
	"strings"

	"github.com/btcsuite/btcd/btcutil/base58"
)

type Address [32]byte

var (
	ErrInvalidAddress   = errors.New("invalid address")
	ErrInvalidPublicKey = errors.New("invalid public key")
)

// Parse parses a base58-encoded Solana public key and validates length == 32 bytes.
func Parse(s string) (Address, error) {
	decoded := base58.Decode(s)

	return FromBytes(decoded)
}

// UnsafeParse parses base58 without validation; panics if decoded length < 32.
func UnsafeParse(s string) Address {
	return UnsafeFromBytes(base58.Decode(s))
}

// FromBytes validates length == 32.
func FromBytes(b []byte) (Address, error) {
	if len(b) != 32 {
		return Address{}, ErrInvalidAddress
	}
	var a Address
	copy(a[:], b)

	return a, nil
}

// UnsafeFromBytes does not validate length; it panics if len(b) < 32.
func UnsafeFromBytes(b []byte) Address {
	var a Address
	copy(a[:], b[:32])

	return a
}

// FromHex parses raw 32-byte hex. Accepts "0x" prefix or without.
func FromHex(str string) (Address, error) {
	str = strings.TrimPrefix(str, "0x") //nolint:revive // modifies-parameter:
	b, err := hex.DecodeString(str)
	if err != nil {
		return Address{}, ErrInvalidAddress
	}

	return FromBytes(b)
}

// UnsafeFromHex parses raw hex without validation; panics on decode issues or short length.
func UnsafeFromHex(str string) Address {
	str = strings.TrimPrefix(str, "0x") //nolint:revive // modifies-parameter:
	b, err := hex.DecodeString(str)
	if err != nil {
		panic(err)
	}

	return UnsafeFromBytes(b)
}

// FromPublicKey derives a Solana address from a base58-encoded ed25519 public key.
// In Solana, the address is the public key itself.
func FromPublicKey(base58PubKey string) (Address, error) {
	addr, err := Parse(base58PubKey)
	if err != nil {
		return Address{}, ErrInvalidPublicKey
	}

	return addr, nil
}

// Bytes returns a copy of address bytes.
func (a Address) Bytes() []byte {
	out := make([]byte, 32)
	copy(out, a[:])

	return out
}

// String returns the base58 representation.
func (a Address) String() string {
	return base58.Encode(a[:])
}

// ToBase58 is an alias for String().
func (a Address) ToBase58() string {
	return a.String()
}

// ToHex returns hex encoding (no 0x prefix).
func (a Address) ToHex() string {
	return hex.EncodeToString(a[:])
}
