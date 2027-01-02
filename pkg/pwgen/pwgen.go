// Package pwgen generates passphrases, PINs, keys, and other random strings.
// Words come from the EFF Diceware Wordlists by default.
//
// It provides the same profiles and templates as the pwgen command, but never
// reads or writes the command's configuration file.
package pwgen

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"gabe565.com/pwgen/internal/funcmap"
	"gabe565.com/pwgen/internal/profile"
	"gabe565.com/pwgen/internal/wordlist"
)

var (
	// ErrProfileNotFound is returned when a profile does not exist.
	ErrProfileNotFound = profile.ErrNotFound
	// ErrInvalidProfile is returned when a profile's parameter is not valid.
	ErrInvalidProfile = errors.New("invalid profile")
	// ErrEmptyWordlist is returned when a wordlist has no words.
	ErrEmptyWordlist = errors.New("empty wordlist")
)

// Generator generates passphrases. Create one with [New].
// It is safe for concurrent use.
type Generator struct {
	tmpl  *template.Template
	param any
}

type options struct {
	words    wordlist.Wordlist
	template string
	param    any
}

// Option configures a [Generator].
//
// Profiles such as [Diceware] and [PIN] are options that choose what to
// generate. If more than one profile or [WithTemplate] is given, the last one
// wins.
type Option func(*options) error

// WithTemplate generates passphrases using a [text/template], with param
// available as the template's dot value. Do not modify param while the
// [Generator] is in use.
//
// See https://github.com/gabe565/pwgen-go/blob/main/docs/pwgen_functions.md for
// the available functions. Templates can read environment variables, so they
// should not come from an untrusted source.
//
// Templates and profiles replace each other, so the last one wins.
func WithTemplate(text string, param any) Option {
	return func(o *options) error {
		o.template = text
		o.param = param
		return nil
	}
}

// WithWordlist sets the words used to generate passphrases.
// The default is [LongWordlist]. The words are copied, and [New] returns
// [ErrEmptyWordlist] if there are none.
func WithWordlist(words []string) Option {
	return func(o *options) error {
		if len(words) == 0 {
			return ErrEmptyWordlist
		}
		o.words = slices.Clone(words)
		return nil
	}
}

// New creates a [Generator].
// By default, it uses [Diceware] with 4 words and [LongWordlist].
func New(opts ...Option) (*Generator, error) {
	ref := profile.DefaultRef()
	o := options{
		template: profile.Defaults()[ref.Name].Template,
		param:    ref.Param,
	}
	for _, opt := range opts {
		if err := opt(&o); err != nil {
			return nil, err
		}
	}
	if o.words == nil {
		o.words = wordlist.EFF_Long()
	}

	tmpl, err := template.New("pwgen").Funcs(funcmap.New(o.words)).Parse(o.template)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}
	return &Generator{tmpl: tmpl, param: o.param}, nil
}

// Generate returns a new passphrase.
func (g *Generator) Generate() (string, error) {
	var buf strings.Builder
	if err := g.tmpl.Execute(&buf, g.param); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	return buf.String(), nil
}

// LongWordlist returns the EFF long wordlist, which contains 7776 words and is
// designed for memorability and password strength.
func LongWordlist() []string {
	return wordlist.EFF_Long()
}

// Short1Wordlist returns the first EFF short wordlist, which contains 1296
// short words. Use more words per passphrase than with [LongWordlist] for
// similar strength.
func Short1Wordlist() []string {
	return wordlist.EFF_Short1()
}

// Short2Wordlist returns the second EFF short wordlist, which contains 1296
// words that are longer than those in [Short1Wordlist], but may be more
// memorable. Use more words per passphrase than with [LongWordlist] for similar
// strength.
func Short2Wordlist() []string {
	return wordlist.EFF_Short2()
}
