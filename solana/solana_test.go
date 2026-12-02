package solana_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/solana"
)

func TestParse(t *testing.T) {
	t.Parallel()

	t.Run("valid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"11111111111111111111111111111112",
			"So11111111111111111111111111111111111111112",
			"9WzDXwBbmkg8ZTbNMqUxvQRAyrZzDsGYdLVL9zYtAWWM",
		}

		for _, s := range testCases {
			_, err := solana.Parse(s)
			require.NoError(t, err, s)
		}
	})

	t.Run("invalid addresses", func(t *testing.T) {
		t.Parallel()

		testCases := []string{
			"invalid",
			"",
			"shortaddress",
			"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb", // EVM address
		}

		for _, s := range testCases {
			_, err := solana.Parse(s)
			require.ErrorIs(t, err, solana.ErrInvalidAddress, s)
		}
	})
}

func TestFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("valid 32 bytes", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 32)
		b[0] = 0x01
		b[31] = 0xFF

		addr, err := solana.FromBytes(b)
		require.NoError(t, err)
		require.NotEmpty(t, addr.String())
		require.Equal(t, addr.String(), addr.ToBase58())
	})

	t.Run("invalid byte length", func(t *testing.T) {
		t.Parallel()

		testCases := [][]byte{
			make([]byte, 31),
			make([]byte, 33),
			nil,
		}

		for _, b := range testCases {
			_, err := solana.FromBytes(b)
			require.ErrorIs(t, err, solana.ErrInvalidAddress)
		}
	})
}

func TestAddress_String_RoundTrip(t *testing.T) {
	t.Parallel()

	original := "11111111111111111111111111111112"

	addr, err := solana.Parse(original)
	require.NoError(t, err)

	require.Equal(t, original, addr.String())
}

func TestAddress_Bytes(t *testing.T) {
	t.Parallel()

	t.Run("returns 32 bytes", func(t *testing.T) {
		t.Parallel()

		addr, err := solana.Parse("11111111111111111111111111111112")
		require.NoError(t, err)

		b := addr.Bytes()
		require.Len(t, b, 32)
	})

	t.Run("roundtrip conversion", func(t *testing.T) {
		t.Parallel()

		originalBytes := make([]byte, 32)
		for i := range originalBytes {
			originalBytes[i] = byte(i)
		}

		addr, err := solana.FromBytes(originalBytes)
		require.NoError(t, err)

		require.Equal(t, originalBytes, addr.Bytes())
	})
}

func TestHex_RoundTrip(t *testing.T) {
	t.Parallel()

	original := "11111111111111111111111111111112"

	a, err := solana.Parse(original)
	require.NoError(t, err)

	h := a.ToHex()
	fromHex, err := solana.FromHex(h)
	require.NoError(t, err)

	require.Equal(t, a.Bytes(), fromHex.Bytes())
	require.Equal(t, a.String(), fromHex.String())
}

func TestUnsafeParse(t *testing.T) {
	t.Parallel()

	a := solana.UnsafeParse("11111111111111111111111111111112")
	require.Len(t, a.Bytes(), 32)
	require.NotEmpty(t, a.String())
}

func TestUnsafeFromBytes(t *testing.T) {
	t.Parallel()

	t.Run("len == 32", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 32)
		for i := range b {
			b[i] = byte(i)
		}

		a := solana.UnsafeFromBytes(b)
		require.Equal(t, b, a.Bytes())
	})

	t.Run("len > 32 uses first 32 bytes", func(t *testing.T) {
		t.Parallel()

		b := make([]byte, 40)
		for i := range b {
			b[i] = byte(i)
		}

		a := solana.UnsafeFromBytes(b)
		require.Equal(t, b[:32], a.Bytes())
	})

	t.Run("len < 32 panics", func(t *testing.T) {
		t.Parallel()

		require.Panics(t, func() {
			_ = solana.UnsafeFromBytes(make([]byte, 31))
		})
	})
}

func TestUnsafeFromHex(t *testing.T) {
	t.Parallel()

	a, err := solana.Parse("11111111111111111111111111111112")
	require.NoError(t, err)

	h := a.ToHex()

	b := solana.UnsafeFromHex(h)
	require.Equal(t, a.Bytes(), b.Bytes())
	require.Equal(t, a.String(), b.String())
}

func TestFromPublicKey(t *testing.T) {
	t.Parallel()

	t.Run("valid ed25519 key", func(t *testing.T) {
		t.Parallel()

		addr, err := solana.FromPublicKey("DQyrAcCrDXQ7NeoqGgDCZwBvWDcYmFCjSb9JtteuvPpz")
		require.NoError(t, err)
		require.Equal(t, "DQyrAcCrDXQ7NeoqGgDCZwBvWDcYmFCjSb9JtteuvPpz", addr.String())
	})

	t.Run("invalid key returns error", func(t *testing.T) {
		t.Parallel()

		_, err := solana.FromPublicKey("invalid")
		require.ErrorIs(t, err, solana.ErrInvalidPublicKey)
	})
}
