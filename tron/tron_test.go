package tron_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/tron"
)

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("valid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"TScEf2tQgPjMSDbkodX3Kk5QHSccec3A8i",
			"TJb6iiMA2AEv8X2TyY9iehz3VGQQbfFjJm",
		}

		for _, s := range testCases {
			_, err := tron.Parse(s)
			require.NoError(t, err, s)
		}
	})

	t.Run("invalid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"invalid",
			"",
			"TN3W4H6rK2ce4vX9YnFQHwKENnHjoxb3m8", // wrong checksum
			"tntcj527omuaxbktxg3gw2u8cshe9fm5wr", // lowercase
			"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb", // EVM address
		}

		for _, s := range testCases {
			_, err := tron.Parse(s)
			require.ErrorIs(t, err, tron.ErrInvalidAddress, s)
		}
	})
}

func TestFromHex(t *testing.T) {
	t.Parallel()

	t.Run("valid hex addresses", func(t *testing.T) {
		t.Parallel()

		// These hex strings are 20-byte raw addresses (no 0x41 prefix),
		// the constructor should prepend Tron mainnet prefix automatically.
		testCases := map[string]string{
			"F5bc85c8B0f6554dDA01A7C39aDa4BB13887971f":   "TYNYPqVYqj7Fv8CqV3AJZ4mmhNuAx7CxHe",
			"0xF5bc85c8B0f6554dDA01A7C39aDa4BB13887971f": "TYNYPqVYqj7Fv8CqV3AJZ4mmhNuAx7CxHe",
			"0x51fae93cd07784bfc3fa90b563feb503d4f1e522": "THSgKCqxbLPTmfZFSqKD9v6iECVHJJ9h1L",
		}

		for h, expected := range testCases {
			a, err := tron.FromHex(h)
			require.NoError(t, err, h)
			require.Equal(t, expected, a.String())
			require.Equal(t, expected, a.ToBase58())
		}
	})

	t.Run("invalid hex addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"invalid",
			"",
			"zzzz",
			"a614f803b6fd780986a42c78ec9c7f77e6ded13", // too short
		}

		for _, h := range testCases {
			_, err := tron.FromHex(h)
			require.ErrorIs(t, err, tron.ErrInvalidAddress, h)
		}
	})
}

func TestFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("valid byte arrays", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			b        []byte
			expected string
		}{
			{
				// Full 21-byte address with 0x41 prefix
				b: []byte{
					0x41, 0xF5, 0xbc, 0x85, 0xc8, 0xB0, 0xf6, 0x55, 0x4d, 0xDA, 0x01,
					0xA7, 0xC3, 0x9a, 0xDa, 0x4B, 0xB1, 0x38, 0x87, 0x97, 0x1f,
				},
				expected: "TYNYPqVYqj7Fv8CqV3AJZ4mmhNuAx7CxHe",
			},
			{
				// 20-byte raw address (prefix will be added automatically)
				b: []byte{
					0xF5, 0xbc, 0x85, 0xc8, 0xB0, 0xf6, 0x55, 0x4d, 0xDA, 0x01,
					0xA7, 0xC3, 0x9a, 0xDa, 0x4B, 0xB1, 0x38, 0x87, 0x97, 0x1f,
				},
				expected: "TYNYPqVYqj7Fv8CqV3AJZ4mmhNuAx7CxHe",
			},
		}

		for _, tc := range testCases {
			a, err := tron.FromBytes(tc.b)
			require.NoError(t, err)
			require.Equal(t, tc.expected, a.String())
		}
	})

	t.Run("invalid byte arrays", func(t *testing.T) {
		t.Parallel()

		testCases := [][]byte{
			{},                 // empty
			{0x41},             // too short
			{0x41, 0xF5, 0xbc}, // too short
			{ // too long
				0x41, 0xF5, 0xbc, 0x85, 0xc8, 0xB0, 0xf6, 0x55, 0x4d, 0xDA, 0x01,
				0xA7, 0xC3, 0x9a, 0xDa, 0x4B, 0xB1, 0x38, 0x87, 0x97, 0x1f, 0x00,
			},
		}

		for _, b := range testCases {
			_, err := tron.FromBytes(b)
			require.ErrorIs(t, err, tron.ErrInvalidAddress)
		}
	})

	t.Run("consistency with FromHex", func(t *testing.T) {
		t.Parallel()

		hexStr := "F5bc85c8B0f6554dDA01A7C39aDa4BB13887971f"
		raw20 := []byte{
			0xF5, 0xbc, 0x85, 0xc8, 0xB0, 0xf6, 0x55, 0x4d, 0xDA, 0x01,
			0xA7, 0xC3, 0x9a, 0xDa, 0x4B, 0xB1, 0x38, 0x87, 0x97, 0x1f,
		}

		fromHex, err := tron.FromHex(hexStr)
		require.NoError(t, err)

		fromBytes, err := tron.FromBytes(raw20)
		require.NoError(t, err)

		require.Equal(t, fromHex.String(), fromBytes.String())
		require.Equal(t, fromHex.Bytes(), fromBytes.Bytes())
	})
}

func TestAddress_Bytes_PrefixAndLength(t *testing.T) {
	t.Parallel()

	a, err := tron.Parse("TN3W4H6rK2ce4vX9YnFQHwKENnHjoxb3m9")
	require.NoError(t, err)

	b := a.Bytes()
	require.Len(t, b, 21)
	require.Equal(t, byte(0x41), b[0]) // Mainnet prefix
}

func TestHex_Base58_RoundTrip(t *testing.T) {
	t.Parallel()

	original := "TN3W4H6rK2ce4vX9YnFQHwKENnHjoxb3m9"

	a, err := tron.Parse(original)
	require.NoError(t, err)

	// Base58 roundtrip via String()
	require.Equal(t, original, a.String())

	// Hex roundtrip (hex is full 21 bytes)
	h := a.ToHex()
	fromHex, err := tron.FromHex(h)
	require.NoError(t, err)
	require.Equal(t, a.Bytes(), fromHex.Bytes())
	require.Equal(t, a.String(), fromHex.String())
}

func TestUnsafeParse(t *testing.T) {
	t.Parallel()

	a := tron.UnsafeParse("TN3W4H6rK2ce4vX9YnFQHwKENnHjoxb3m9")
	require.Len(t, a.Bytes(), 21)
	require.NotEmpty(t, a.String())
}

func TestUnsafeFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("len == 20 prefixes", func(t *testing.T) {
		t.Parallel()

		raw20 := make([]byte, 20)
		raw20[0] = 0xAA

		a := tron.UnsafeFromBytes(raw20)
		b := a.Bytes()
		require.Len(t, b, 21)
		require.Equal(t, byte(0x41), b[0])
		require.Equal(t, raw20, b[1:])
	})

	t.Run("len >= 21 copies first 21 bytes", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 25)
		for i := range b {
			b[i] = byte(i)
		}

		a := tron.UnsafeFromBytes(b)
		require.Equal(t, b[:21], a.Bytes())
	})

	t.Run("len < 20 panics", func(t *testing.T) {
		t.Parallel()

		require.Panics(t, func() {
			_ = tron.UnsafeFromBytes(make([]byte, 19))
		})
	})
}

func TestUnsafeFromHex(t *testing.T) {
	t.Parallel()

	a, err := tron.Parse("TN3W4H6rK2ce4vX9YnFQHwKENnHjoxb3m9")
	require.NoError(t, err)

	h := a.ToHex()

	b := tron.UnsafeFromHex(h)
	require.Equal(t, a.Bytes(), b.Bytes())
	require.Equal(t, a.String(), b.String())
}

func TestFromPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("valid compressed key", func(t *testing.T) {
		t.Parallel()

		addr, err := tron.FromPublicKey(
			"0367692ab8f406b42dbef49a662c83990875b266da3137da6b48b8229139012dca",
		)
		require.NoError(t, err)
		require.Equal(t, "TQxwySmKgRHA7sV7PWn7moqp6XvrVRnP58", addr.String())
	})

	t.Run("invalid key returns error", func(t *testing.T) {
		t.Parallel()

		_, err := tron.FromPublicKey("invalid")
		require.ErrorIs(t, err, tron.ErrInvalidPublicKey)
	})
}
