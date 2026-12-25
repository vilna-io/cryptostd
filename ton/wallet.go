package ton

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"strings"
)

// WalletVersion is a standard wallet contract.
type WalletVersion uint8

const (
	WalletV4R2 WalletVersion = iota + 1
	WalletV5R1
)

// MaxSubwallet is the largest subwallet number: the 15 bits wallet v5r1 gives it.
const MaxSubwallet = 1<<15 - 1

var (
	ErrInvalidPublicKey = errors.New("invalid public key")
	ErrInvalidWallet    = errors.New("invalid wallet")
)

const (
	publicKeyLen = 32

	// v4r2DefaultWalletID is the wallet id of subwallet 0 of wallet v4r2 in workchain 0.
	v4r2DefaultWalletID = 698983191

	// v5r1ClientContext marks a v5r1 wallet id as a client context:
	// workchain 0 and wallet version 0 leave the bits between it and the
	// subwallet number zero.
	v5r1ClientContext = 1 << 31

	mainnetGlobalID int32 = -239
	testnetGlobalID int32 = -3
)

// codeCell is the representation hash and depth of a wallet's code cell.
type codeCell struct {
	hash  [sha256.Size]byte
	depth uint16
}

// FromPublicKey returns the address, in workchain 0 of net, of the standard
// wallet contract of the given version whose owner is the Ed25519 public key
// hexPubKey (64 hex characters, with or without "0x"), with the given
// subwallet number. Subwallet 0 is the address wallet applications show.
//
// It returns ErrInvalidPublicKey for a key that is not 32 bytes of hex,
// ErrInvalidWallet for an unknown version or a subwallet above MaxSubwallet,
// and ErrInvalidAddress for an unknown network.
//
// The key is checked for length only: the contract stores any 256 bits, and
// bits that are not a valid Ed25519 point simply cannot sign for the wallet.
func FromPublicKey(net Network, version WalletVersion, subwallet uint32, hexPubKey string) (Address, error) {
	if !validNetwork(net) {
		return Address{}, ErrInvalidAddress
	}
	if subwallet > MaxSubwallet {
		return Address{}, ErrInvalidWallet
	}

	key, err := hex.DecodeString(strings.TrimPrefix(hexPubKey, "0x"))
	if err != nil || len(key) != publicKeyLen {
		return Address{}, ErrInvalidPublicKey
	}

	var (
		code codeCell
		data bits
	)
	switch version {
	case WalletV4R2:
		code = v4r2Code()
		data.uint(0, 32) // sequence number
		data.uint(uint64(v4r2DefaultWalletID+subwallet), 32)
		data.bytes(key)
		data.uint(0, 1) // no plugins
	case WalletV5R1:
		code = v5r1Code()
		data.uint(1, 1)  // signature allowed
		data.uint(0, 32) // sequence number
		data.uint(uint64((v5r1ClientContext|subwallet)^uint32(globalID(net))), 32)
		data.bytes(key)
		data.uint(0, 1) // no extensions
	default:
		return Address{}, ErrInvalidWallet
	}

	account := stateInitHash(code, data.hash())

	return UnsafeFromBytes(net, 0, account[:]), nil
}

func globalID(net Network) int32 {
	if net == Testnet {
		return testnetGlobalID
	}

	return mainnetGlobalID
}

func v4r2Code() codeCell {
	return codeCell{
		hash:  mustHash("feb5ff6820e2ff0d9483e7e0d62c817d846789fb4ae580c878866d959dabd5c0"),
		depth: 7,
	}
}

func v5r1Code() codeCell {
	return codeCell{
		hash:  mustHash("20834b7b72b112147e1b2fb457b84e74d1a30f04f737d4f62a668e9552d2b72f"),
		depth: 6,
	}
}

func mustHash(s string) [sha256.Size]byte {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != sha256.Size {
		panic("ton: invalid code hash constant")
	}

	return [sha256.Size]byte(b)
}

// stateInitHash is the representation hash of a StateInit cell holding code
// and data and nothing else. Its 5 data bits are 00110: no split depth, not
// special, code present, data present, no library. With the completion bit
// they make the byte 0x34. The data cell has no references, so its depth is 0.
func stateInitHash(code codeCell, dataHash [sha256.Size]byte) [sha256.Size]byte {
	b := make([]byte, 0, 3+2+2+2*sha256.Size)
	b = append(b, 2, 1, 0x34) // two references, 5 data bits, the data bits
	b = binary.BigEndian.AppendUint16(b, code.depth)
	b = binary.BigEndian.AppendUint16(b, 0)
	b = append(b, code.hash[:]...)
	b = append(b, dataHash[:]...)

	return sha256.Sum256(b)
}

// bits accumulates the data of a cell bit by bit, most significant bit first.
type bits struct {
	buf []byte
	n   int // number of bits written
}

// uint writes the low n bits of v.
func (w *bits) uint(v uint64, n int) {
	for i := n - 1; i >= 0; i-- {
		if w.n%8 == 0 {
			w.buf = append(w.buf, 0)
		}
		if v>>i&1 == 1 {
			w.buf[w.n/8] |= 0x80 >> (w.n % 8)
		}
		w.n++
	}
}

func (w *bits) bytes(b []byte) {
	for _, c := range b {
		w.uint(uint64(c), 8)
	}
}

// hash is the representation hash of an ordinary cell without references
// holding the bits written: descriptor bytes d1 = 0 (no references) and
// d2 = floor(n/8) + ceil(n/8), then the data, an incomplete last byte being
// completed with a 1 bit and zeros.
func (w *bits) hash() [sha256.Size]byte {
	data := make([]byte, len(w.buf))
	copy(data, w.buf)
	if w.n%8 != 0 {
		data[w.n/8] |= 0x80 >> (w.n % 8)
	}

	b := make([]byte, 0, 2+len(data))
	b = append(b, 0, byte(w.n/8+(w.n+7)/8))
	b = append(b, data...)

	return sha256.Sum256(b)
}
