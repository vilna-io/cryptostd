package bip

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil/v2/hdkeychain"
)

var (
	ErrInvalidExtendedKey      = errors.New("invalid extended key")
	ErrExpectedPublicKey       = errors.New("expected public key, got private key")
	ErrUnsupportedKeyDepth     = errors.New("unsupported extended key depth: expected 3 (account) or 4 (change/index)")
	ErrExpectedAccountKey      = errors.New("expected account-level key (depth=3)")
	ErrExpectedExtendedKey     = errors.New("expected extended key (depth=4)")
	ErrDeriveChangeFailed      = errors.New("failed to derive change")
	ErrDeriveAddressFailed     = errors.New("failed to derive address")
	ErrGetECPubKeyFailed       = errors.New("failed to get EC public key")
	ErrAddressGenerationFailed = errors.New("address generation failed")
)

// PublicKeyKind represents the type of public key (account or extended).
type PublicKeyKind int

const (
	// PublicKeyKindAccount represents an account-level key (depth=3).
	PublicKeyKindAccount PublicKeyKind = iota
	// PublicKeyKindExtended represents an extended/change-level key (depth=4).
	PublicKeyKindExtended
)

// PublicKey is the common interface for all BIP32 public keys.
type PublicKey interface {
	// String returns the serialized extended public key.
	String() string

	// Kind returns the type of public key (account or extended).
	Kind() PublicKeyKind

	// Depth returns the derivation depth of this key.
	Depth() uint8

	// internal returns the underlying hdkeychain.ExtendedKey (for internal use).
	internal() *hdkeychain.ExtendedKey
}

// AccountPublicKey represents a BIP32 account-level public key (depth=3).
// It can derive change branches (external/internal) and addresses.
type AccountPublicKey struct {
	key *hdkeychain.ExtendedKey
}

// ExtendedPublicKey represents a BIP32 change-level public key (depth=4).
// It can only derive addresses directly.
type ExtendedPublicKey struct {
	key *hdkeychain.ExtendedKey
}

// ParsePublicKey parses an extended public key string and returns
// the appropriate type based on its depth.
func ParsePublicKey(xpub string) (PublicKey, error) {
	key, err := hdkeychain.NewKeyFromString(xpub)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidExtendedKey, err)
	}

	if key.IsPrivate() {
		return nil, ErrExpectedPublicKey
	}

	switch key.Depth() {
	case 3:
		return &AccountPublicKey{key: key}, nil
	case 4:
		return &ExtendedPublicKey{key: key}, nil
	default:
		return nil, fmt.Errorf("%w: got depth %d", ErrUnsupportedKeyDepth, key.Depth())
	}
}

// NewAccountPublicKey creates a new account-level public key from a string.
// The key must have depth=3.
func NewAccountPublicKey(xpub string) (*AccountPublicKey, error) {
	publicKey, err := ParsePublicKey(xpub)
	if err != nil {
		return nil, err
	}

	accountKey, ok := publicKey.(*AccountPublicKey)
	if !ok {
		return nil, fmt.Errorf("%w, got depth=%d", ErrExpectedAccountKey, publicKey.Depth())
	}

	return accountKey, nil
}

// NewExtendedPublicKey creates a new extended/change-level public key from a string.
// The key must have depth=4.
func NewExtendedPublicKey(xpub string) (*ExtendedPublicKey, error) {
	publicKey, err := ParsePublicKey(xpub)
	if err != nil {
		return nil, err
	}

	extKey, ok := publicKey.(*ExtendedPublicKey)
	if !ok {
		return nil, fmt.Errorf("%w, got depth=%d", ErrExpectedExtendedKey, publicKey.Depth())
	}

	return extKey, nil
}

// --- AccountPublicKey methods ---

// String returns the serialized extended public key.
func (pk *AccountPublicKey) String() string {
	return pk.key.String()
}

// Kind returns PublicKeyKindAccount for account-level keys.
func (*AccountPublicKey) Kind() PublicKeyKind {
	return PublicKeyKindAccount
}

// Depth returns the derivation depth (always 3 for account keys).
func (pk *AccountPublicKey) Depth() uint8 {
	return pk.key.Depth()
}

// DeriveExternal derives the external change branch (index 0).
// Returns an ExtendedPublicKey that can be used to derive addresses.
func (pk *AccountPublicKey) DeriveExternal() (*ExtendedPublicKey, error) {
	return pk.DeriveChange(0)
}

// DeriveInternal derives the internal change branch (index 1).
// Returns an ExtendedPublicKey that can be used to derive addresses.
func (pk *AccountPublicKey) DeriveInternal() (*ExtendedPublicKey, error) {
	return pk.DeriveChange(1)
}

// DeriveChange derives a change branch at the specified index.
// Common values are 0 (external) and 1 (internal).
func (pk *AccountPublicKey) DeriveChange(change uint32) (*ExtendedPublicKey, error) {
	changeKey, err := pk.key.Derive(change)
	if err != nil {
		return nil, fmt.Errorf("%w %d: %w", ErrDeriveChangeFailed, change, err)
	}

	return &ExtendedPublicKey{key: changeKey}, nil
}

// DeriveExternalAddress derives an external address at the given index.
// This is a convenience method that combines DeriveExternal() and DeriveAddress().
func (pk *AccountPublicKey) DeriveExternalAddress(
	generator AddressGenerator,
	index uint32,
) (string, error) {
	extKey, err := pk.DeriveExternal()
	if err != nil {
		return "", err
	}

	return extKey.DeriveAddress(generator, index)
}

// DeriveInternalAddress derives an internal (change) address at the given index.
// This is a convenience method that combines DeriveInternal() and DeriveAddress().
func (pk *AccountPublicKey) DeriveInternalAddress(
	generator AddressGenerator,
	index uint32,
) (string, error) {
	intKey, err := pk.DeriveInternal()
	if err != nil {
		return "", err
	}

	return intKey.DeriveAddress(generator, index)
}

// internal returns the underlying hdkeychain.ExtendedKey.
func (pk *AccountPublicKey) internal() *hdkeychain.ExtendedKey {
	return pk.key
}

// --- ExtendedPublicKey methods ---

// String returns the serialized extended public key.
func (pk *ExtendedPublicKey) String() string {
	return pk.key.String()
}

// Kind returns PublicKeyKindExtended for extended keys.
func (*ExtendedPublicKey) Kind() PublicKeyKind {
	return PublicKeyKindExtended
}

// Depth returns the derivation depth (always 4 for extended keys).
func (pk *ExtendedPublicKey) Depth() uint8 {
	return pk.key.Depth()
}

// DeriveAddress derives an address at the given index using the provided generator.
func (pk *ExtendedPublicKey) DeriveAddress(
	generator AddressGenerator,
	index uint32,
) (string, error) {
	addressKey, err := pk.key.Derive(index)
	if err != nil {
		return "", fmt.Errorf("%w at index %d: %w", ErrDeriveAddressFailed, index, err)
	}

	pubKey, err := addressKey.ECPubKey()
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrGetECPubKeyFailed, err)
	}

	addr, err := generator(pubKey)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrAddressGenerationFailed, err)
	}

	return addr, nil
}

// internal returns the underlying hdkeychain.ExtendedKey.
func (pk *ExtendedPublicKey) internal() *hdkeychain.ExtendedKey {
	return pk.key
}

// --- Type definitions ---

// AddressGenerator is a function that generates an address from a public key.
type AddressGenerator func(pub *btcec.PublicKey) (string, error)
