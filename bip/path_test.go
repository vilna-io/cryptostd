package bip_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/vilna-io/cryptostd/bip"
)

func TestNewPath(t *testing.T) {
	t.Parallel()

	path := bip.NewPath(44, 0, 0)
	require.Equal(t, uint32(44), path.Purpose())
	require.Equal(t, uint32(0), path.CoinType())
	require.Equal(t, uint32(0), path.Account())
	require.False(t, path.HasChange())
	require.False(t, path.HasIndex())
}

func TestPath_SetChange(t *testing.T) {
	t.Parallel()

	p := bip.NewPath(44, 0, 0)
	p = p.SetChange(1)
	change, ok := p.Change()
	require.True(t, ok)
	require.Equal(t, uint32(1), change)
	require.True(t, p.HasChange())
}

func TestPath_SetIndex(t *testing.T) {
	t.Parallel()

	p := bip.NewPath(44, 0, 0).SetChange(1)
	p = p.SetIndex(5)
	index, ok := p.Index()
	require.True(t, ok)
	require.Equal(t, uint32(5), index)
	require.True(t, p.HasIndex())
}

func TestPath_Depth(t *testing.T) {
	t.Parallel()

	t.Run("account only", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0)
		require.Equal(t, 3, p.Depth())
	})

	t.Run("with change", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(0)
		require.Equal(t, 4, p.Depth())
	})

	t.Run("with change and index", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(0).SetIndex(0)
		require.Equal(t, 5, p.Depth())
	})
}

func TestPath_TypeChecks(t *testing.T) {
	t.Parallel()

	t.Run("IsAccount", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0)
		require.True(t, p.IsAccount())
	})

	t.Run("IsChange", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(0)
		require.True(t, p.IsChange())
	})

	t.Run("IsAddress", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(0).SetIndex(0)
		require.True(t, p.IsAddress())
	})
}

func TestPath_String(t *testing.T) {
	t.Parallel()

	t.Run("account only", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0)
		require.Equal(t, "m/44'/0'/0'", p.String())
	})

	t.Run("with change", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(1)
		require.Equal(t, "m/44'/0'/0'/1", p.String())
	})

	t.Run("with change and index", func(t *testing.T) {
		t.Parallel()
		p := bip.NewPath(44, 0, 0).SetChange(1).SetIndex(5)
		require.Equal(t, "m/44'/0'/0'/1/5", p.String())
	})
}

func TestParsePath_Valid(t *testing.T) {
	t.Parallel()

	t.Run("account only", func(t *testing.T) {
		t.Parallel()
		p, err := bip.ParsePath("m/44'/0'/0'")
		require.NoError(t, err)
		require.Equal(t, uint32(44), p.Purpose())
		require.Equal(t, uint32(0), p.CoinType())
		require.Equal(t, uint32(0), p.Account())
		require.False(t, p.HasChange())
		require.False(t, p.HasIndex())
	})

	t.Run("with change and index", func(t *testing.T) {
		t.Parallel()
		p, err := bip.ParsePath("m/44'/0'/0'/1/5")
		require.NoError(t, err)
		require.Equal(t, uint32(44), p.Purpose())
		require.Equal(t, uint32(0), p.CoinType())
		require.Equal(t, uint32(0), p.Account())
		change, ok := p.Change()
		require.True(t, ok)
		require.Equal(t, uint32(1), change)
		index, ok := p.Index()
		require.True(t, ok)
		require.Equal(t, uint32(5), index)
	})
}

func TestParsePath_Errors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		err   error
	}{
		{"", bip.ErrEmptyPath},
		{"n/44'/0'/0'", bip.ErrInvalidPrefix},
		{"m/44'/0'", bip.ErrInvalidPath},
		{"m/44'/0'/0'/1/2/3", bip.ErrInvalidPath},
		{"m/44/0'/0'", bip.ErrPurposeInvalid},
		{"m/44'/x'/0'", bip.ErrCoinTypeInvalid},
		{"m/44'/0'/x'", bip.ErrAccountInvalid},
		{"m/44'/0'/0'/a", bip.ErrChangeInvalid},
		{"m/44'/0'/0'/0/b", bip.ErrIndexInvalid},
	}

	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			t.Parallel()
			_, err := bip.ParsePath(c.input)
			require.ErrorIs(t, err, c.err)
		})
	}
}
