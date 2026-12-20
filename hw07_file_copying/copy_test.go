package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopy(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "in"), filepath.Join(dir, "out")

	require.NoError(t, os.WriteFile(src, []byte("abcdef"), 0o600))

	for _, tc := range []struct {
		offset, limit int64
		want          string
	}{
		{0, 0, "abcdef"}, {1, 3, "bcd"}, {4, 99, "ef"}, {6, 0, ""},
	} {
		require.NoError(t, Copy(src, dst, tc.offset, tc.limit))
		data, err := os.ReadFile(dst)

		require.NoError(t, err)
		require.Equal(t, tc.want, string(data))
	}

	require.ErrorIs(t, Copy(src, dst, 7, 0), ErrOffsetExceedsFileSize)
	require.ErrorIs(t, Copy(src, dst, -1, 0), os.ErrInvalid)
	require.ErrorIs(t, Copy(src, dst, 0, -1), os.ErrInvalid)
	require.ErrorIs(t, Copy(src, src, 0, 0), ErrUnsupportedFile)
	require.ErrorIs(t, Copy(dir, dst, 0, 0), ErrUnsupportedFile)
	require.ErrorIs(t, Copy(dst+"missing", dst, 0, 0), os.ErrNotExist)
}
