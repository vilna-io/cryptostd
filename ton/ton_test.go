package ton_test

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/ton"
)

const (
	rawAccount = "b113a994b5024a16719f69139328eb759596c38a25f59028b146fecdc3621dfe"
	mainnetURL = "UQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_p0p"
)

// canonical returns the non-bounceable URL-safe spelling that the vectors
// give for the account and network of row, if they give one.
func canonical(rows []addressVector, row addressVector) (string, bool) {
	for _, r := range rows {
		if r.Raw == row.Raw && r.Network == row.Network && !r.Bounceable {
			return r.URL, true
		}
	}

	return "", false
}

func TestParse_everySpellingOfAnAccountIsOneAddress(t *testing.T) {
	t.Parallel()

	v := loadVectors(t)
	for _, row := range v.Addresses {
		want, haveCanonical := canonical(v.Addresses, row)
		for _, s := range []string{row.URL, row.Std} {
			addr, err := ton.Parse(s)
			require.NoError(t, err, s)
			require.Equal(t, network(t, row.Network), addr.Network(), s)
			require.Equal(t, row.Raw, addr.Raw(), s)
			if haveCanonical {
				require.Equal(t, want, addr.String(), s)
			} else {
				again, err := ton.Parse(addr.String())
				require.NoError(t, err, s)
				require.Equal(t, addr, again, s)
			}

			wantWorkchain := int8(0)
			if strings.HasPrefix(row.Raw, "-1:") {
				wantWorkchain = -1
			}
			require.Equal(t, wantWorkchain, addr.Workchain(), s)
		}
	}
}

// crc16 is CRC16-CCITT (XMODEM): polynomial 0x1021, initial value 0.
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

// friendly encodes a tag, a workchain byte and a 32-byte account with a valid checksum.
func friendly(tag, workchain byte) string {
	payload := make([]byte, 34, 36)
	payload[0] = tag
	payload[1] = workchain
	crc := crc16(payload)
	payload = append(payload, byte(crc>>8), byte(crc))

	return base64.RawURLEncoding.EncodeToString(payload)
}

func TestParse_refuses(t *testing.T) {
	t.Parallel()

	// The helper must agree with the checksum of a real address.
	_, err := ton.Parse(friendly(0x51, 0x00))
	require.NoError(t, err)

	testCases := map[string]string{
		"empty":                 "",
		"47 characters":         mainnetURL[:47],
		"49 characters":         mainnetURL + "A",
		"checksum":              mainnetURL[:47] + "q",
		"mixed alphabets":       "UQD7-b+_vvvvv77777-----_vvvvv77777-----_vvvvv86I",
		"raw form":              "0:" + rawAccount,
		"unknown tag":           friendly(0x00, 0x00),
		"unsupported workchain": friendly(0x51, 0x01),
		// base64 decoders skip line breaks, so 48 characters can hold fewer than 36 bytes.
		"line break at the end":        mainnetURL[:47] + "\n",
		"line break at the start":      "\n" + mainnetURL[1:],
		"line breaks for the checksum": mainnetURL[:44] + "\r\n\r\n",
	}

	for name, s := range testCases {
		_, err := ton.Parse(s)
		require.ErrorIs(t, err, ton.ErrInvalidAddress, name)
	}
}

func TestParseRaw(t *testing.T) {
	t.Parallel()

	v := loadVectors(t)
	for _, row := range v.Addresses {
		if row.Network != "mainnet" || row.Bounceable {
			continue
		}
		addr, err := ton.ParseRaw(ton.Mainnet, row.Raw)
		require.NoError(t, err, row.Raw)
		require.Equal(t, row.URL, addr.String(), row.Raw)
	}

	t.Run("upper-case hex", func(t *testing.T) {
		t.Parallel()

		addr, err := ton.ParseRaw(ton.Mainnet, "0:"+strings.ToUpper(rawAccount))
		require.NoError(t, err)
		require.Equal(t, "0:"+rawAccount, addr.Raw())
	})

	t.Run("refuses", func(t *testing.T) {
		t.Parallel()

		testCases := map[string]string{
			"plus sign":       "+0:" + rawAccount,
			"leading zero":    "00:" + rawAccount,
			"workchain 1":     "1:" + rawAccount,
			"padded minus":    "-01:" + rawAccount,
			"63 hex":          "0:" + rawAccount[:63],
			"65 hex":          "0:" + rawAccount + "0",
			"non-hex":         "0:" + rawAccount[:63] + "g",
			"without a colon": rawAccount,
		}

		for name, s := range testCases {
			_, err := ton.ParseRaw(ton.Mainnet, s)
			require.ErrorIs(t, err, ton.ErrInvalidAddress, name)
		}
	})
}

func TestFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("round trip", func(t *testing.T) {
		t.Parallel()

		for _, workchain := range []int8{0, -1} {
			account := make([]byte, 32)
			account[0], account[31] = 0x01, 0xff

			addr, err := ton.FromBytes(ton.Testnet, workchain, account)
			require.NoError(t, err)
			require.Equal(t, account, addr.Bytes())
			require.Equal(t, workchain, addr.Workchain())
			require.Equal(t, ton.Testnet, addr.Network())

			account[0] = 0x02
			require.Equal(t, byte(0x01), addr.Bytes()[0], "the address must not alias its input")
		}
	})

	t.Run("refuses", func(t *testing.T) {
		t.Parallel()

		_, err := ton.FromBytes(ton.Mainnet, 0, make([]byte, 31))
		require.ErrorIs(t, err, ton.ErrInvalidAddress)
		_, err = ton.FromBytes(ton.Mainnet, 0, make([]byte, 33))
		require.ErrorIs(t, err, ton.ErrInvalidAddress)
		_, err = ton.FromBytes(ton.Mainnet, 1, make([]byte, 32))
		require.ErrorIs(t, err, ton.ErrInvalidAddress)
		_, err = ton.FromBytes(ton.Network(2), 0, make([]byte, 32))
		require.ErrorIs(t, err, ton.ErrInvalidAddress)
	})

	t.Run("bytes are a copy", func(t *testing.T) {
		t.Parallel()

		addr, err := ton.Parse(mainnetURL)
		require.NoError(t, err)
		b := addr.Bytes()
		b[0] ^= 0xff
		require.Equal(t, "0:"+rawAccount, addr.Raw())
	})
}

func TestUnsafeFromBytes(t *testing.T) {
	t.Parallel()

	addr, err := ton.ParseRaw(ton.Mainnet, "0:"+rawAccount)
	require.NoError(t, err)
	require.Equal(t, addr, ton.UnsafeFromBytes(ton.Mainnet, 0, addr.Bytes()))
	require.Panics(t, func() { ton.UnsafeFromBytes(ton.Mainnet, 0, make([]byte, 31)) })
}

func TestUnsafeParse(t *testing.T) {
	t.Parallel()

	v := loadVectors(t)
	for _, row := range v.Addresses {
		want, err := ton.Parse(row.URL)
		require.NoError(t, err, row.URL)
		require.Equal(t, want, ton.UnsafeParse(row.URL), row.URL)
	}

	require.PanicsWithValue(t, ton.ErrInvalidAddress, func() { ton.UnsafeParse(mainnetURL[:47]) })
}

func TestAddress_isComparable(t *testing.T) {
	t.Parallel()

	nonBounceable, err := ton.Parse(mainnetURL)
	require.NoError(t, err)
	bounceable, err := ton.Parse("EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs")
	require.NoError(t, err)
	testnet, err := ton.Parse("0QCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_iaj")
	require.NoError(t, err)

	// Map keys use ==, so the set holds one entry per distinct address.
	set := map[ton.Address]struct{}{nonBounceable: {}, bounceable: {}}
	require.Len(t, set, 1)
	set[testnet] = struct{}{}
	require.Len(t, set, 2)
}

// The zero value is a real account, not an "unset" marker: it spells and
// parses as the Mainnet address 0:00…00.
func TestAddress_zeroValueIsTheMainnetZeroAccount(t *testing.T) {
	t.Parallel()

	const zero = "UQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAJKZ"

	require.Equal(t, zero, ton.Address{}.String())

	parsed, err := ton.Parse(zero)
	require.NoError(t, err)
	require.Equal(t, ton.Address{}, parsed)
}
