package clipboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXclipRejectsInput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xclip"), []byte("#!/bin/sh\nread -r text\necho \"$text\" >&2\nexit 5\n"), 0o700))
	err := CopyText(t.Context(), "private\n")
	require.ErrorContains(t, err, "exit status 5")
	require.NotContains(t, err.Error(), "private")
}

func TestXclipExitsBeforeReadingAllInput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xclip"), []byte("#!/bin/sh\nexit 0\n"), 0o700))
	require.Error(t, CopyText(t.Context(), strings.Repeat("x", 2<<20)))
}
