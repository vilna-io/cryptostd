package ton

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
)

// Network is the TON network an address is spelled for.
type Network uint8

const (
	Mainnet Network = iota
	Testnet
)

var ErrInvalidAddress = errors.New("invalid address")

const (
	accountLen  = 32
	friendlyLen = 36 // tag, workchain, account, CRC16
	encodedLen  = 48 // friendlyLen bytes in base64 without padding

	tagBounceable    = 0x11
	tagNonBounceable = 0x51
	tagTestnet       = 0x80
)

// Address is a standard TON address: a network, a workchain (0 or -1) and a
// 32-byte account id. Addresses are comparable with ==; the bounceable flag of
// a spelling is not part of the address.
//
// The zero value is the Mainnet account 0:00…00, a real address, so it cannot
// stand for "no address": keep a pointer or a separate flag for that.
type Address struct {
	net       Network
	workchain int8
	account   [accountLen]byte
}

// Parse parses a user-friendly address in either base64 alphabet (URL-safe or
// standard, not both in one string), bounceable or not. The network comes from
// the spelling's testnet flag. The raw "<workchain>:<hex>" form is refused:
// it carries neither a network nor a checksum; use ParseRaw for it.
func Parse(s string) (Address, error) {
	if len(s) != encodedLen {
		return Address{}, ErrInvalidAddress
	}

	// The base64 decoders skip line breaks, so 48 characters do not guarantee 36 bytes.
	b, err := decodeFriendly(s)
	if err != nil || len(b) != friendlyLen {
		return Address{}, ErrInvalidAddress
	}

	if binary.BigEndian.Uint16(b[34:]) != crc16(b[:34]) {
		return Address{}, ErrInvalidAddress
	}

	switch b[0] &^ tagTestnet {
	case tagBounceable, tagNonBounceable:
	default:
		return Address{}, ErrInvalidAddress
	}

	workchain := int8(b[1])
	if !validWorkchain(workchain) {
		return Address{}, ErrInvalidAddress
	}

	return UnsafeFromBytes(networkOf(b[0]), workchain, b[2:34]), nil
}

// UnsafeParse decodes a user-friendly address without checking its checksum,
// tag or workchain. It is meant for values already validated. It panics with
// ErrInvalidAddress if s does not decode to 36 bytes.
func UnsafeParse(s string) Address {
	b, err := decodeFriendly(s)
	if err != nil || len(b) != friendlyLen {
		panic(ErrInvalidAddress)
	}

	return UnsafeFromBytes(networkOf(b[0]), int8(b[1]), b[2:34])
}

// ParseRaw parses the raw form "<workchain>:<64 hex characters>" with
// workchain "0" or "-1". Hex may be in either case. The raw form does not say
// which network it belongs to, so the caller names it.
func ParseRaw(net Network, s string) (Address, error) {
	prefix, account, ok := strings.Cut(s, ":")
	if !ok || len(account) != 2*accountLen {
		return Address{}, ErrInvalidAddress
	}

	var workchain int8
	switch prefix {
	case "0":
		workchain = 0
	case "-1":
		workchain = -1
	default:
		return Address{}, ErrInvalidAddress
	}

	b, err := hex.DecodeString(account)
	if err != nil {
		return Address{}, ErrInvalidAddress
	}

	return FromBytes(net, workchain, b)
}

// FromBytes builds an address from a workchain (0 or -1) and a 32-byte account id.
func FromBytes(net Network, workchain int8, account []byte) (Address, error) {
	if len(account) != accountLen || !validNetwork(net) || !validWorkchain(workchain) {
		return Address{}, ErrInvalidAddress
	}

	return UnsafeFromBytes(net, workchain, account), nil
}

// UnsafeFromBytes builds an address without checking the network, the
// workchain or the length of account. It copies the first 32 bytes of account
// and panics if account is shorter.
func UnsafeFromBytes(net Network, workchain int8, account []byte) Address {
	return Address{net: net, workchain: workchain, account: [accountLen]byte(account[:accountLen])}
}

// Network returns the network the address belongs to.
func (a Address) Network() Network {
	return a.net
}

// Workchain returns the workchain: 0 (basechain) or -1 (masterchain).
func (a Address) Workchain() int8 {
	return a.workchain
}

// Bytes returns a copy of the 32-byte account id.
func (a Address) Bytes() []byte {
	out := make([]byte, accountLen)
	copy(out, a.account[:])

	return out
}

// String returns the canonical spelling: user-friendly, URL-safe alphabet,
// non-bounceable, with the testnet flag on Testnet ("UQ…" on Mainnet and
// "0Q…" on Testnet in workchain 0).
func (a Address) String() string {
	tag := byte(tagNonBounceable)
	if a.net == Testnet {
		tag |= tagTestnet
	}

	b := make([]byte, 0, friendlyLen)
	b = append(b, tag, byte(a.workchain))
	b = append(b, a.account[:]...)
	b = binary.BigEndian.AppendUint16(b, crc16(b))

	return base64.RawURLEncoding.EncodeToString(b)
}

// Raw returns the raw form "<workchain>:<64 lower-case hex characters>".
func (a Address) Raw() string {
	return strconv.Itoa(int(a.workchain)) + ":" + hex.EncodeToString(a.account[:])
}

// decodeFriendly decodes s in the URL-safe alphabet or, failing that, in the
// standard one. A string mixing the two alphabets decodes in neither.
func decodeFriendly(s string) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err == nil {
		return b, nil
	}

	return base64.RawStdEncoding.DecodeString(s) //nolint:wrapcheck // callers map every failure to their own error
}

func networkOf(tag byte) Network {
	if tag&tagTestnet != 0 {
		return Testnet
	}

	return Mainnet
}

func validNetwork(net Network) bool {
	return net == Mainnet || net == Testnet
}

func validWorkchain(workchain int8) bool {
	return workchain == 0 || workchain == -1
}

// crc16 is CRC16-CCITT as TON uses it: polynomial 0x1021, initial value 0.
func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}

	return crc
}
