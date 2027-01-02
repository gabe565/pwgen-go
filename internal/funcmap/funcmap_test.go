package funcmap

import (
	"reflect"
	"strings"
	"testing"
	"text/template"

	"gabe565.com/pwgen/internal/rand"
	"gabe565.com/pwgen/internal/wordlist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_randInt(t *testing.T) {
	funcs := New(wordlist.EFF_Short1())

	// Sprig's math/rand implementation must be replaced
	assert.Equal(t,
		reflect.ValueOf(rand.IntRange).Pointer(),
		reflect.ValueOf(funcs["randInt"]).Pointer(),
	)

	tmpl, err := template.New("").Funcs(funcs).Parse("{{ randInt 5 6 }}")
	require.NoError(t, err)

	var buf strings.Builder
	require.NoError(t, tmpl.Execute(&buf, nil))
	assert.Equal(t, "5", buf.String())
}
