package evm_test

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/evm"
)

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("valid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"0x0000000000000000000000000000000000000000",
			"0x0e09fabb73bd3ade0a17ecc321fd13a19e81ce82",
			"0xcF6BB5389c92Bdda8a3747Ddb454cB7a64626C63",
		}

		for _, s := range testCases {
			_, err := evm.Parse(s)
			require.NoError(t, err, s)
		}
	})

	t.Run("single-case input carries no checksum and is accepted", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"0xcf6bb5389c92bdda8a3747ddb454cb7a64626c63",
			"0xCF6BB5389C92BDDA8A3747DDB454CB7A64626C63",
			"cf6bb5389c92bdda8a3747ddb454cb7a64626c63",
		}

		for _, s := range testCases {
			addr, err := evm.Parse(s)
			require.NoError(t, err, s)
			require.Equal(t, "0xcF6BB5389c92Bdda8a3747Ddb454cB7a64626C63", addr.String(), s)
		}
	})

	t.Run("mixed-case input with a wrong EIP-55 checksum is rejected", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"0xCF6BB5389c92Bdda8a3747Ddb454cB7a64626C63", // first letter flipped
			"0xcf6BB5389c92Bdda8a3747Ddb454cB7a64626C63", // second letter flipped
			"cF6BB5389c92Bdda8a3747Ddb454cB7a64626c63",   // last letter flipped, no prefix
		}

		for _, s := range testCases {
			_, err := evm.Parse(s)
			require.ErrorIs(t, err, evm.ErrInvalidAddress, s)
		}
	})

	t.Run("invalid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"invalid",
			"",
			"0xZZZZ",
			"1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa", // Bitcoin address
		}

		for _, s := range testCases {
			_, err := evm.Parse(s)
			require.ErrorIs(t, err, evm.ErrInvalidAddress, s)
		}
	})
}

func TestParseAnyCase(t *testing.T) {
	t.Parallel()

	want := "0xcF6BB5389c92Bdda8a3747Ddb454cB7a64626C63"
	for _, input := range []string{want, strings.ToLower(want), strings.ToUpper(want), "0xCF6BB5389c92Bdda8a3747Ddb454cB7a64626C63"} {
		address, err := evm.ParseAnyCase(input)
		require.NoError(t, err, input)
		require.Equal(t, want, address.String())
	}
	for _, input := range []string{"", "0x1234", "0x" + strings.Repeat("a", 41), "0x" + strings.Repeat("g", 40), " " + want} {
		_, err := evm.ParseAnyCase(input)
		require.ErrorIs(t, err, evm.ErrInvalidAddress, input)
	}
}

func TestAddress_String_EIP55Vectors(t *testing.T) {
	t.Parallel()

	// Test vectors published in EIP-55.
	vectors := []string{
		"0x5aAeb6053F3E94C9b9A09f33669435E7Ef1BeAed",
		"0xfB6916095ca1df60bB79Ce92cE3Ea74c37c5d359",
		"0xdbF03B407c01E7cD3CBea99509d93f8DDDC8C6FB",
		"0xD1220A0cf47c7B9Be7A2E6BA89F429762e7b9aDb",
	}

	for _, want := range vectors {
		fromLower, err := evm.Parse(strings.ToLower(want))
		require.NoError(t, err, want)
		require.Equal(t, want, fromLower.String(), want)

		fromChecksummed, err := evm.Parse(want)
		require.NoError(t, err, want)
		require.Equal(t, want, fromChecksummed.String(), want)
	}
}

func TestFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("valid 20 bytes", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 20)
		b[0] = 0x74
		b[1] = 0x2d

		addr, err := evm.FromBytes(b)
		require.NoError(t, err)
		require.NotEmpty(t, addr.String())
	})

	t.Run("invalid byte length", func(t *testing.T) {
		t.Parallel()

		testCases := [][]byte{
			make([]byte, 19),
			make([]byte, 21),
			nil,
		}

		for _, b := range testCases {
			_, err := evm.FromBytes(b)
			require.ErrorIs(t, err, evm.ErrInvalidAddress)
		}
	})
}

func TestAddress_String_Checksummed(t *testing.T) {
	t.Parallel()

	addr, err := evm.Parse("0x55d398326f99059ff775485246999027b3197955")
	require.NoError(t, err)

	// Canonical EIP-55 checksum representation
	require.Equal(t, "0x55d398326f99059fF775485246999027B3197955", addr.String())
	require.Equal(t, addr.String(), addr.ToHex())
}

func TestAddress_Bytes(t *testing.T) {
	t.Parallel()

	addr, err := evm.Parse("0x55d398326f99059ff775485246999027b3197955")
	require.NoError(t, err)

	b := addr.Bytes()
	require.Len(t, b, 20)

	expected, _ := hex.DecodeString("55d398326f99059ff775485246999027b3197955")
	require.Equal(t, expected, b)
}

func TestRoundTrip_Parse_FromBytes(t *testing.T) {
	t.Parallel()

	original := "0x55d398326f99059ff775485246999027b3197955"

	parsed, err := evm.Parse(original)
	require.NoError(t, err)

	fromB, err := evm.FromBytes(parsed.Bytes())
	require.NoError(t, err)

	// Both should yield the same canonical string representation
	require.Equal(t, parsed.String(), fromB.String())
}

func TestUnsafeFromHex(t *testing.T) {
	t.Parallel()

	// UnsafeFromHex should never return an error; it trusts input.
	// We only check it produces a stable 20-byte value and a non-empty string.
	a := evm.UnsafeFromHex("0x55d398326f99059ff775485246999027b3197955")
	require.Len(t, a.Bytes(), 20)
	require.NotEmpty(t, a.String())
}

func TestUnsafeFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("len == 20", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 20)
		b[0] = 0x12

		a := evm.UnsafeFromBytes(b)
		require.Equal(t, b, a.Bytes())
	})

	t.Run("len > 20 uses first 20 bytes", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 21)
		for i := range b {
			b[i] = byte(i)
		}

		a := evm.UnsafeFromBytes(b)
		require.Equal(t, b[:20], a.Bytes())
	})

	t.Run("len < 20 panics", func(t *testing.T) {
		t.Parallel()

		require.Panics(t, func() {
			_ = evm.UnsafeFromBytes(make([]byte, 19))
		})
	})
}

func TestFromPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("valid compressed key", func(t *testing.T) {
		t.Parallel()

		addr, err := evm.FromPublicKey(
			"03063d937c26a09eaf23c6bc9d6914be71f0e32ddc9f4de15d836b89959647ca6f",
		)
		require.NoError(t, err)
		require.Equal(t, "0xeeb31DCDC2E626F4d3834E5124EF868d48fFDEa5", addr.String())
	})

	t.Run("valid key with 0x prefix", func(t *testing.T) {
		t.Parallel()

		addr, err := evm.FromPublicKey(
			"0x03063d937c26a09eaf23c6bc9d6914be71f0e32ddc9f4de15d836b89959647ca6f",
		)
		require.NoError(t, err)
		require.Equal(t, "0xeeb31DCDC2E626F4d3834E5124EF868d48fFDEa5", addr.String())
	})

	t.Run("invalid key returns error", func(t *testing.T) {
		t.Parallel()

		_, err := evm.FromPublicKey("invalid")
		require.ErrorIs(t, err, evm.ErrInvalidPublicKey)
	})
}
