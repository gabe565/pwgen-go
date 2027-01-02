package pwgen

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerator_Generate(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want string
	}{
		{"default", nil, `^([A-Z][A-Za-z-]*\d?(-|$)){4,}$`},
		{"profile", []Option{PIN(6)}, `^\d{6}$`},
		{"template", []Option{WithTemplate("{{ alpha . }}!", 8)}, `^[A-Za-z]{8}!$`},
		{"wordlist", []Option{Words(3), WithWordlist([]string{"test"})}, `^test test test$`},
		{"last option wins", []Option{WithTemplate("abc", nil), PIN(6)}, `^\d{6}$`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := New(tt.opts...)
			require.NoError(t, err)
			got, err := g.Generate()
			require.NoError(t, err)
			assert.Regexp(t, tt.want, got)
		})
	}

	t.Run("execute error", func(t *testing.T) {
		g, err := New(WithTemplate("{{ num . }}", -1))
		require.NoError(t, err)
		got, err := g.Generate()
		require.Error(t, err)
		assert.Empty(t, got)
	})
}

func TestGenerator_Generate_concurrent(t *testing.T) {
	g, err := New(AlphaNum(32))
	require.NoError(t, err)

	const workers, perWorker = 8, 200
	var seen sync.Map
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for range perWorker {
				got, err := g.Generate()
				if !assert.NoError(t, err) { //nolint:testifylint // require must not be used in a goroutine
					return
				}
				_, dup := seen.LoadOrStore(got, struct{}{})
				assert.False(t, dup)
			}
		})
	}
	wg.Wait()
}

func TestNew_errors(t *testing.T) {
	_, err := New(Diceware(0))
	require.ErrorIs(t, err, ErrInvalidProfile)

	_, err = New(WithWordlist(nil))
	require.ErrorIs(t, err, ErrEmptyWordlist)

	_, err = New(WithTemplate("{{ alpha", nil))
	require.Error(t, err)
}

func TestWithWordlist_clones(t *testing.T) {
	words := []string{"before"}
	g, err := New(WithTemplate("{{ word }}", nil), WithWordlist(words))
	require.NoError(t, err)
	words[0] = "after"

	got, err := g.Generate()
	require.NoError(t, err)
	assert.Equal(t, "before", got)
}

func TestWordlists(t *testing.T) {
	assert.Len(t, LongWordlist(), 7776)
	assert.Len(t, Short1Wordlist(), 1296)
	assert.Len(t, Short2Wordlist(), 1296)

	g, err := New(Words(10), WithWordlist(Short1Wordlist()))
	require.NoError(t, err)
	got, err := g.Generate()
	require.NoError(t, err)
	for word := range strings.SplitSeq(got, " ") {
		assert.True(t, slices.Contains(Short1Wordlist(), word))
	}
}
