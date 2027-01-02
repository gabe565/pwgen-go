package wordlist

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_file(t *testing.T) {
	write := func(t *testing.T, content string) string {
		path := filepath.Join(t.TempDir(), "words.txt")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		return path
	}

	t.Run("loads words and skips blank lines", func(t *testing.T) {
		got, err := Load(write(t, "one\n\ntwo\nthree"))
		require.NoError(t, err)
		assert.Equal(t, Wordlist{"one", "two", "three"}, got)
	})

	t.Run("line too long", func(t *testing.T) {
		long := strings.Repeat("a", bufio.MaxScanTokenSize+1)
		got, err := Load(write(t, "one\n"+long+"\ntwo\n"))
		require.ErrorIs(t, err, bufio.ErrTooLong)
		assert.Nil(t, got)
	})

	t.Run("read error", func(t *testing.T) {
		_, err := Load(t.TempDir())
		require.Error(t, err)
	})
}
